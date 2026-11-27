package e2e

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/betta-labs/bettagate/internal/auth"
	domainAPIKey "github.com/betta-labs/bettagate/internal/domain/apikey"
	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
	gwHandler "github.com/betta-labs/bettagate/internal/gateway/handler"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/openai"
	"github.com/betta-labs/bettagate/internal/routing"
)

const testRawKey = "sk-betta-e2e-test-key-123"

// buildGateway mirrors the data-plane wiring in internal/app/app.go: real
// auth (SHA-256 hash lookup), rate limit, quota, and the full 7-step pipeline
// in front of a mock upstream. Requests must pass the same checks a production
// BettaGate request would.
func buildGateway(t *testing.T, upstream *httptest.Server, priceLookup pipeline.PriceLookupFunc) (*httptest.Server, chan *domainUsage.UsageEvent) {
	t.Helper()

	resolver := routing.NewMemoryResolver()
	resolver.RegisterResolvedRoute(&routing.ResolvedRoute{
		MatchModel: "gpt-4o",
		Strategy:   "failover",
		Targets: []routing.RouteTarget{
			{ProviderID: "prov-e2e-1", ModelID: "m-gpt-4o", UpstreamModel: "gpt-4o"},
		},
	})

	providerLookup := func(providerID string) (provider.Provider, error) {
		if providerID != "prov-e2e-1" {
			return nil, fmt.Errorf("unknown provider %q", providerID)
		}
		return openai.NewClient(providerID, "E2E-OpenAI", upstream.URL, "mock-key", nil), nil
	}

	usageChan := make(chan *domainUsage.UsageEvent, 16)
	dataPipeline := pipeline.NewDataPipeline(nil, resolver, providerLookup, nil, usageChan, nil, priceLookup)
	chatHandler := &gwHandler.PipelineChatHandler{Pipeline: dataPipeline}

	keyHash := auth.HashAPIKey(testRawKey)
	apikeyLookup := func(ctx context.Context, hash string) (*domainAPIKey.APIKey, error) {
		if hash != keyHash {
			return nil, nil
		}
		return &domainAPIKey.APIKey{
			ID:     "key-e2e-1",
			OrgID:  "00000000-0000-0000-0000-000000000001",
			Status: "active",
		}, nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", chatHandler.ChatCompletions)
	mux.HandleFunc("/v1/embeddings", chatHandler.Embeddings)

	handler := gwMiddleware.AuthMiddleware(apikeyLookup)(
		gwMiddleware.RateLimitMiddleware(gwMiddleware.NewMemoryRateLimiter(600))(
			gwMiddleware.QuotaMiddleware(func(context.Context, string, string, string, string) (*gwMiddleware.QuotaSnapshot, error) {
				return nil, nil
			})(mux),
		),
	)

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv, usageChan
}

func mockUpstreamOpenAI(statusCode int, responseBody string, requestCount *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestCount != nil {
			atomic.AddInt32(requestCount, 1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_, _ = w.Write([]byte(responseBody))
	}))
}

func mockUpstreamOpenAIStream(statusCode int, chunks []string, requestCount *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestCount != nil {
			atomic.AddInt32(requestCount, 1)
		}
		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			_, _ = w.Write([]byte(`{"error":{"message":"stream upstream error"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		for _, chunk := range chunks {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
			if flusher != nil {
				flusher.Flush()
			}
		}
		_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
		if flusher != nil {
			flusher.Flush()
		}
	}))
}

const mockResponseJSON = `{
  "id": "chatcmpl-e2e-123",
  "object": "chat.completion",
  "created": 1677652288,
  "model": "gpt-4o",
  "choices": [{
    "index": 0,
    "message": {
      "role": "assistant",
      "content": "Hello E2E!"
    },
    "finish_reason": "stop"
  }],
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 5,
    "total_tokens": 15
  }
}`

func doChat(t *testing.T, gatewayURL, apiKey, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest("POST", gatewayURL+"/v1/chat/completions", strings.NewReader(body))
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("gateway request failed: %v", err)
	}
	return resp
}

func TestE2E_NonStreaming_ChatCompletions(t *testing.T) {
	var upstreamCount int32
	upstream := mockUpstreamOpenAI(200, mockResponseJSON, &upstreamCount)
	defer upstream.Close()

	gateway, usageChan := buildGateway(t, upstream, nil)

	resp := doChat(t, gateway.URL, testRawKey, `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}`)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode gateway response: %v", err)
	}
	if body["id"] != "chatcmpl-e2e-123" {
		t.Errorf("unexpected response id: %v", body["id"])
	}
	if upstreamCount == 0 {
		t.Errorf("request never reached upstream mock — gateway did not proxy the call")
	}

	select {
	case evt := <-usageChan:
		if evt.OrgID == "" || evt.TotalTokens != 15 {
			t.Errorf("unexpected usage event: org=%q tokens=%d", evt.OrgID, evt.TotalTokens)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout waiting for usage event")
	}
}

func TestE2E_Streaming_ChatCompletions(t *testing.T) {
	var upstreamCount int32
	upstream := mockUpstreamOpenAIStream(200, []string{
		`{"id":"c1","choices":[{"delta":{"content":"E2E Stream"}}]}`,
	}, &upstreamCount)
	defer upstream.Close()

	gateway, _ := buildGateway(t, upstream, nil)

	resp := doChat(t, gateway.URL, testRawKey, `{"model":"gpt-4o","stream":true,"messages":[{"role":"user","content":"hello"}]}`)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Errorf("expected SSE content type, got %q", ct)
	}

	scanner := bufio.NewScanner(resp.Body)
	receivedDone := false
	hasContent := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "E2E Stream") {
			hasContent = true
		}
		if strings.Contains(line, "[DONE]") {
			receivedDone = true
		}
	}

	if !hasContent {
		t.Errorf("expected stream to contain 'E2E Stream'")
	}
	if !receivedDone {
		t.Errorf("expected stream to end with '[DONE]'")
	}
	if upstreamCount == 0 {
		t.Errorf("stream request never reached upstream mock")
	}
}

func TestE2E_UsageEvent_CarriesEstimatedCost(t *testing.T) {
	upstream := mockUpstreamOpenAI(200, mockResponseJSON, nil)
	defer upstream.Close()

	// gpt-4o-ish pricing: $3 / 1M input, $15 / 1M output.
	priceLookup := func(_ context.Context, _, modelID string) (float64, float64, bool) {
		if modelID != "m-gpt-4o" {
			return 0, 0, false
		}
		return 3.0, 15.0, true
	}

	gateway, usageChan := buildGateway(t, upstream, priceLookup)
	resp := doChat(t, gateway.URL, testRawKey, `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	select {
	case evt := <-usageChan:
		if evt.EstimatedCost == nil {
			t.Fatalf("expected estimated_cost to be set")
		}
		want := 10.0/1_000_000.0*3.0 + 5.0/1_000_000.0*15.0
		if *evt.EstimatedCost-want > 1e-12 {
			t.Errorf("estimated cost = %v, want %v", *evt.EstimatedCost, want)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout waiting for usage event")
	}
}

func TestE2E_Unauthorized_Rejected(t *testing.T) {
	upstream := mockUpstreamOpenAI(200, mockResponseJSON, nil)
	defer upstream.Close()

	gateway, _ := buildGateway(t, upstream, nil)

	resp := doChat(t, gateway.URL, "", `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without API key, got %d", resp.StatusCode)
	}
}

func TestE2E_UnknownKey_Rejected(t *testing.T) {
	upstream := mockUpstreamOpenAI(200, mockResponseJSON, nil)
	defer upstream.Close()

	gateway, _ := buildGateway(t, upstream, nil)
	resp := doChat(t, gateway.URL, "sk-betta-wrong-key-999999", `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown API key, got %d", resp.StatusCode)
	}
}
