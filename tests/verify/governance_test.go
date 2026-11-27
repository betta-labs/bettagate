package verify

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTPMEnforcement(t *testing.T) {
	if !stackUp() {
		t.Skip("gateway stack not reachable")
	}

	srv, _ := startMockUpstream(t)
	c := newAPIClient()
	deleteModelRoutes(c, "tpm-model")

	// 1. Provider
	var prov struct {
		ID string `json:"id"`
	}
	if err := c.post(adminBase+"/providers", map[string]any{
		"name":            "tpm-prov",
		"type":            "openai-compatible",
		"base_url":        hostURL(t, srv),
		"api_key":         "mock-key",
		"selected_models": []string{"tpm-model"},
	}, &prov); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/providers/" + prov.ID) })

	// 2. API Key with low TPM limit (20 tokens/min)
	// Mock upstream returns 15 tokens per request.
	// So 1st request should pass, 2nd should fail.
	var key struct {
		ID     string `json:"id"`
		RawKey string `json:"raw_key"`
	}
	tpmLimit := 20
	if err := c.post(adminBase+"/api-keys", map[string]any{
		"name": "tpm-key", "tpm_limit": tpmLimit,
	}, &key); err != nil {
		t.Fatalf("create api key: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/api-keys?id=" + key.ID) })

	// 3. First request (15 tokens)
	payload := `{"model":"tpm-model","messages":[{"role":"user","content":"hello"}]}`
	req, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key.RawKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("1st request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("1st request failed: %d %s", resp.StatusCode, string(body))
	}
	resp.Body.Close()

	// Wait for async usage recording to catch up
	time.Sleep(1 * time.Second)

	// 4. Second request (should fail with 429)
	req2, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions", strings.NewReader(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+key.RawKey)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("2nd request: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusTooManyRequests {
		t.Errorf("2nd request status = %d, want 429", resp2.StatusCode)
	}

	if limit := resp2.Header.Get("X-RateLimit-Limit-Tokens"); limit != fmt.Sprintf("%d", tpmLimit) {
		t.Errorf("X-RateLimit-Limit-Tokens = %q, want %d", limit, tpmLimit)
	}
}

func TestConcurrencyLimit(t *testing.T) {
	if !stackUp() {
		t.Skip("gateway stack not reachable")
	}

	// Mock upstream that sleeps for 2 seconds to hold the connection
	srv := startSlowMockUpstream(t, 2*time.Second)
	c := newAPIClient()
	deleteModelRoutes(c, "slow-model")

	// 1. Provider
	var prov struct {
		ID string `json:"id"`
	}
	if err := c.post(adminBase+"/providers", map[string]any{
		"name":            "slow-prov",
		"type":            "openai-compatible",
		"base_url":        hostURL(t, srv),
		"api_key":         "mock-key",
		"selected_models": []string{"slow-model"},
	}, &prov); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/providers/" + prov.ID) })

	// 2. API Key with MaxConcurrency = 1
	var key struct {
		ID     string `json:"id"`
		RawKey string `json:"raw_key"`
	}
	if err := c.post(adminBase+"/api-keys", map[string]any{
		"name": "concurrency-key", "max_concurrency": 1,
	}, &key); err != nil {
		t.Fatalf("create api key: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/api-keys?id=" + key.ID) })

	// 3. Start 1st request in background
	payload := `{"model":"slow-model","messages":[{"role":"user","content":"hello"}]}`
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key.RawKey)
		resp, _ := http.DefaultClient.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
	}()

	// Wait a bit for the 1st request to reach the gateway and take the slot
	time.Sleep(500 * time.Millisecond)

	// 4. Second request should fail immediately with 429
	req2, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions", strings.NewReader(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+key.RawKey)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("2nd request: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusTooManyRequests {
		t.Errorf("2nd request status = %d, want 429", resp2.StatusCode)
	}

	body, _ := io.ReadAll(resp2.Body)
	if !strings.Contains(string(body), "concurrency_limit") {
		t.Errorf("error body missing concurrency_limit: %s", string(body))
	}

	wg.Wait()
}

func startSlowMockUpstream(t *testing.T, d time.Duration) *httptest.Server {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(d)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-slow","model":"slow-model",
			"choices":[{"index":0,"message":{"role":"assistant","content":"pong"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}
		}`))
	})
	srv := httptest.NewUnstartedServer(handler)
	_ = srv.Listener.Close()
	ln, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}
