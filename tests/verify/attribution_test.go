// Package verify contains end-to-end verification against a live BettaGate
// stack (docker compose up -d --build). It is skipped when the stack is not
// reachable, so `go test ./...` still works in plain CI runs.
//
// Scenario (P0 acceptance):
//   - create an Application, an openai-compatible Provider pointing at a local
//     mock upstream, and an API Key bound to the Application;
//   - send 10 chat requests (8 success + 2 upstream failure);
//   - assert the ledger records the real model name, the bound application,
//     correct status, and an explainable error_code on failures.
package verify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	adminBase = "http://localhost:8081/api/v1"
	dataBase  = "http://localhost:8080"
)

type apiClient struct {
	hc    *http.Client
	token string
}

func newAPIClient() *apiClient {
	return &apiClient{hc: &http.Client{Timeout: 30 * time.Second}, token: os.Getenv("BG_ADMIN_TOKEN")}
}

func (c *apiClient) do(method, url string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s %s -> %d: %s", method, url, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (c *apiClient) post(url string, body any, out any) error {
	return c.do(http.MethodPost, url, body, out)
}
func (c *apiClient) get(url string, out any) error { return c.do(http.MethodGet, url, nil, out) }
func (c *apiClient) del(url string) error          { return c.do(http.MethodDelete, url, nil, nil) }

// startMockUpstream returns an OpenAI-compatible chat completion server bound
// on all interfaces so the gateway container can reach it via
// host.docker.internal. Requests containing "trigger-fail" return 500.
func startMockUpstream(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var calls atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		calls.Add(1)
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "trigger-fail") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"mock upstream failure","type":"upstream_error","code":"mock_failed"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-verify","model":"verify-model",
			"choices":[{"index":0,"message":{"role":"assistant","content":"pong"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}
		}`))
	})

	srv := httptest.NewUnstartedServer(handler)
	srv.Listener.Close()
	ln, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, &calls
}

func hostURL(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	if host := os.Getenv("VERIFY_UPSTREAM_HOST"); host != "" {
		return fmt.Sprintf("http://%s:%d", host, port)
	}
	return fmt.Sprintf("http://host.docker.internal:%d", port)
}

func stackUp() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8081/healthz", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// deleteModelRoutes removes routing rules for a match_model so repeated runs
// (or runs after a gateway restart) never resolve to a stale provider.
func deleteModelRoutes(c *apiClient, model string) {
	var res struct {
		Data []struct {
			ID         string `json:"id"`
			MatchModel string `json:"match_model"`
		} `json:"data"`
	}
	if err := c.get(adminBase+"/routing/rules", &res); err != nil {
		return
	}
	for _, r := range res.Data {
		if r.MatchModel == model {
			_ = c.del(adminBase + "/routing/rules/" + r.ID)
		}
	}
}

type usageRow struct {
	ModelID       *string  `json:"model_id"`
	AppID         *string  `json:"application_id"`
	Status        string   `json:"status"`
	ErrorCode     *string  `json:"error_code"`
	TotalTokens   int      `json:"total_tokens"`
	EstimatedCost *float64 `json:"estimated_cost"`
}

func TestAttributionEndToEnd(t *testing.T) {
	if !stackUp() {
		t.Skip("gateway stack not reachable; start it with: docker compose up -d --build")
	}

	srv, mockCalls := startMockUpstream(t)
	c := newAPIClient()
	deleteModelRoutes(c, "verify-model")

	// 1. Application
	var app struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	appName := fmt.Sprintf("verify-app-%d", time.Now().UnixNano())
	if err := c.post(adminBase+"/applications", map[string]any{
		"name": appName, "type": "verification", "status": "active",
	}, &app); err != nil {
		t.Fatalf("create application: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/applications/" + app.ID) })

	// 2. Provider (openai-compatible) + auto model/route
	var prov struct {
		ID string `json:"id"`
	}
	if err := c.post(adminBase+"/providers", map[string]any{
		"name":            fmt.Sprintf("verify-prov-%d", time.Now().UnixNano()),
		"type":            "openai-compatible",
		"base_url":        hostURL(t, srv),
		"api_key":         "mock-key",
		"selected_models": []string{"verify-model"},
	}, &prov); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/providers/" + prov.ID) })

	// 2b. Price the model so cost estimation is exercised end-to-end.
	const defaultOrg = "00000000-0000-0000-0000-000000000001"
	if err := c.post(adminBase+"/model-prices", map[string]any{
		"organization_id": defaultOrg,
		"model_id":        "verify-model",
		"input_price":     2.5,
		"output_price":    10.0,
	}, nil); err != nil {
		t.Fatalf("upsert model price: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/model-prices/verify-model?organization_id=" + defaultOrg) })

	// 3. API key bound to the application
	var key struct {
		ID     string  `json:"id"`
		RawKey string  `json:"raw_key"`
		AppID  *string `json:"application_id"`
	}
	if err := c.post(adminBase+"/api-keys", map[string]any{
		"name": "verify-key", "application_id": app.ID,
	}, &key); err != nil {
		t.Fatalf("create api key: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/api-keys?id=" + key.ID) })
	if key.AppID == nil || *key.AppID != app.ID {
		t.Fatalf("key not bound to application: got %v, want %s", key.AppID, app.ID)
	}

	// 4. Send 10 requests: 8 success + 2 upstream failures
	const total = 10
	for i := 0; i < total; i++ {
		content := "hello"
		if i >= 8 {
			content = "trigger-fail"
		}
		payload := fmt.Sprintf(`{"model":"verify-model","messages":[{"role":"user","content":%q}]}`, content)
		req, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key.RawKey)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	if mockCalls.Load() < total {
		t.Fatalf("mock upstream calls = %d, want >= %d (requests did not reach the provider)", mockCalls.Load(), total)
	}

	// 5. Assert the ledger (async persistence — poll)
	var rows []usageRow
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		var res struct {
			Data []usageRow `json:"data"`
		}
		if err := c.get(adminBase+"/usage/requests?limit=50", &res); err == nil {
			rows = nil
			for _, r := range res.Data {
				if r.AppID != nil && *r.AppID == app.ID {
					rows = append(rows, r)
				}
			}
			if len(rows) == total {
				break
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	if len(rows) != total {
		t.Fatalf("ledger has %d rows for app, want %d (async usage persistence lag?)", len(rows), total)
	}

	var success, failed int
	const wantCost = (10*2.5 + 5*10.0) / 1_000_000 // prompt=10@2.5 + completion=5@10 per 1M
	for _, r := range rows {
		if r.ModelID == nil || *r.ModelID != "verify-model" {
			t.Errorf("row model_id = %v, want verify-model (real model name must be recorded)", r.ModelID)
		}
		switch r.Status {
		case "success":
			success++
			if r.TotalTokens != 15 {
				t.Errorf("success row tokens = %d, want 15", r.TotalTokens)
			}
			if r.EstimatedCost == nil {
				t.Errorf("success row missing estimated_cost")
			} else if d := *r.EstimatedCost - wantCost; d > 1e-9 || d < -1e-9 {
				t.Errorf("success row estimated_cost = %v, want ~%v", *r.EstimatedCost, wantCost)
			}
		case "error":
			failed++
			if r.ErrorCode == nil || *r.ErrorCode == "" {
				t.Errorf("error row missing explainable error_code")
			}
		default:
			t.Errorf("unexpected status %q", r.Status)
		}
	}
	if success != 8 || failed != 2 {
		t.Errorf("success=%d failed=%d, want 8/2", success, failed)
	}

	// 6. Per-application rollup must show the bound application name.
	var apps struct {
		Data []struct {
			AppName       string `json:"app_name"`
			TotalRequests int    `json:"total_requests"`
		} `json:"data"`
	}
	if err := c.get(adminBase+"/usage/apps?organization_id=*", &apps); err != nil {
		t.Fatalf("usage/apps: %v", err)
	}
	found := false
	for _, a := range apps.Data {
		if a.AppName == app.Name {
			found = true
			if a.TotalRequests != total {
				t.Errorf("app %s requests = %d, want %d", app.Name, a.TotalRequests, total)
			}
		}
	}
	if !found {
		t.Errorf("application %q missing from usage/apps rollup", app.Name)
	}
}
