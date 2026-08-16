package verify

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestSameModelFailover proves the P0-3 acceptance: two providers behind one
// logical model; killing the primary upstream must not stop the service.
func TestSameModelFailover(t *testing.T) {
	if !stackUp() {
		t.Skip("gateway stack not reachable; start it with: docker compose up -d --build")
	}

	primary, _ := startMockUpstream(t)
	backup, _ := startMockUpstream(t)
	c := newAPIClient()
	deleteModelRoutes(c, "failover-model")

	provA := createCompatibleProvider(t, c, "failover-a", hostURL(t, primary))
	provB := createCompatibleProvider(t, c, "failover-b", hostURL(t, backup))
	t.Cleanup(func() { _ = c.del(adminBase + "/providers/" + provB) })
	t.Cleanup(func() { _ = c.del(adminBase + "/providers/" + provA) })

	var rule struct {
		ID string `json:"id"`
	}
	if err := c.post(adminBase+"/routing/rules", map[string]any{
		"match_model": "failover-model",
		"strategy":    "failover",
		"targets": []map[string]any{
			{"provider_id": provA, "model_id": "failover-model", "priority": 1, "weight": 100},
			{"provider_id": provB, "model_id": "failover-model", "priority": 2, "weight": 100},
		},
	}, &rule); err != nil {
		t.Fatalf("create failover rule: %v", err)
	}
	t.Cleanup(func() { _ = c.del(adminBase + "/routing/rules/" + rule.ID) })

	var key struct {
		RawKey string `json:"raw_key"`
	}
	if err := c.post(adminBase+"/api-keys", map[string]any{"name": "verify-failover-key"}, &key); err != nil {
		t.Fatalf("create key: %v", err)
	}

	send := func() int {
		req, _ := http.NewRequest(http.MethodPost, dataBase+"/v1/chat/completions",
			strings.NewReader(`{"model":"failover-model","messages":[{"role":"user","content":"hi"}]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key.RawKey)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp.StatusCode
	}

	// 1. Both upstreams up — request succeeds.
	if code := send(); code != http.StatusOK {
		t.Fatalf("baseline request: expected 200, got %d", code)
	}

	// 2. Kill the primary upstream — the service must keep answering via backup.
	primary.Close()
	for i := 0; i < 5; i++ {
		if code := send(); code != http.StatusOK {
			t.Fatalf("request %d after primary outage: expected 200 via failover, got %d", i, code)
		}
	}

	// 3. Ledger must show the last requests attributed to the backup provider.
	time.Sleep(500 * time.Millisecond)
	var res struct {
		Data []struct {
			ProviderID *string `json:"provider_id"`
			Status     string  `json:"status"`
		} `json:"data"`
	}
	if err := c.get(adminBase+"/usage/requests?limit=10", &res); err != nil {
		t.Fatalf("usage/requests: %v", err)
	}
	var viaBackup int
	for _, r := range res.Data {
		if r.ProviderID != nil && *r.ProviderID == provB && r.Status == "success" {
			viaBackup++
		}
	}
	if viaBackup < 5 {
		t.Errorf("expected >=5 success rows via backup provider, got %d", viaBackup)
	}
}

func createCompatibleProvider(t *testing.T, c *apiClient, name, baseURL string) string {
	t.Helper()
	var prov struct {
		ID string `json:"id"`
	}
	if err := c.post(adminBase+"/providers", map[string]any{
		"name": fmt.Sprintf("verify-%s-%d", name, time.Now().UnixNano()),
		"type": "openai-compatible", "base_url": baseURL, "api_key": "mock-key",
	}, &prov); err != nil {
		t.Fatalf("create provider %s: %v", name, err)
	}
	return prov.ID
}
