package verify

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestApplicationBudgetSoftHard proves the P0-2 acceptance: an application
// budget enforced on real traffic — soft threshold emits X-Budget-Warning,
// hard threshold rejects with 429 budget_exceeded.
//
// Each mock chat request costs $0.000075 (10 prompt @ $2.5 + 5 completion @ $10
// per 1M tokens). With budget $0.00009 and soft ratio 0.8:
//
//	req1: spend 0           -> 200
//	req2: spend $0.000075   -> soft band ($0.000072) -> 200 + X-Budget-Warning
//	req3: spend $0.00015    -> over budget -> 429 budget_exceeded
func TestApplicationBudgetSoftHard(t *testing.T) {
	if !stackUp() {
		t.Skip("gateway stack not reachable; start it with: docker compose up -d --build")
	}

	srv, _ := startMockUpstream(t)
	c := newAPIClient()
	deleteModelRoutes(c, "verify-model")

	var app struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	appName := fmt.Sprintf("verify-budget-%d", time.Now().UnixNano())
	if err := c.post(adminBase+"/applications", map[string]any{
		"name": appName, "type": "verification", "status": "active",
		"monthly_budget_usd": 0.00009,
	}, &app); err != nil {
		t.Fatalf("create budgeted application: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/applications/" + app.ID) })

	var prov struct {
		ID string `json:"id"`
	}
	if err := c.post(adminBase+"/providers", map[string]any{
		"name":            fmt.Sprintf("verify-budget-prov-%d", time.Now().UnixNano()),
		"type":            "openai-compatible",
		"base_url":        hostURL(t, srv),
		"api_key":         "mock-key",
		"selected_models": []string{"verify-model"},
	}, &prov); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/providers/" + prov.ID) })

	var key struct {
		RawKey string `json:"raw_key"`
	}
	if err := c.post(adminBase+"/api-keys", map[string]any{
		"name": "verify-budget-key", "application_id": app.ID,
	}, &key); err != nil {
		t.Fatalf("create key: %v", err)
	}

	send := func() (*http.Response, string) {
		req, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions",
			strings.NewReader(`{"model":"verify-model","messages":[{"role":"user","content":"hi"}]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key.RawKey)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, string(body)
	}

	// Drive spend across the soft band ($0.000072) into the hard limit
	// ($0.00009). Async usage persistence means the header appears on the
	// request that observes spend in the soft band, then 429 budget_exceeded.
	var softSeen, hardSeen bool
	for i := 0; i < 10; i++ {
		time.Sleep(400 * time.Millisecond)
		resp, body := send()
		switch {
		case resp.StatusCode == http.StatusOK && resp.Header.Get("X-Budget-Warning") != "":
			softSeen = true
		case resp.StatusCode == http.StatusTooManyRequests && strings.Contains(body, "budget_exceeded"):
			hardSeen = true
		case resp.StatusCode != http.StatusOK:
			t.Fatalf("unexpected status %d: %s", resp.StatusCode, body)
		}
		if softSeen && hardSeen {
			break
		}
	}
	if !softSeen || !hardSeen {
		t.Fatalf("app budget acceptance failed: soft warning seen = %v, hard rejection seen = %v", softSeen, hardSeen)
	}
	t.Log("soft warning header + hard 429 budget_exceeded both observed")
}
