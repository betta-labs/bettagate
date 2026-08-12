package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
	gwHandler "github.com/betta-labs/bettagate/internal/gateway/handler"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/openai"
	"github.com/betta-labs/bettagate/internal/routing"
)

// setupMockGateway sets up an in-memory DataPipeline and HTTP handler wired to mock upstream HTTP servers.
func setupMockGateway(targets []routing.RouteTarget, mockServers map[string]*httptest.Server) (*pipeline.DataPipeline, http.Handler) {
	resolver := routing.NewMemoryResolver()
	resolver.RegisterResolvedRoute(&routing.ResolvedRoute{
		MatchModel: "gpt-4o",
		Strategy:   "failover",
		Targets:    targets,
	})

	providerLookup := func(providerID string) (provider.Provider, error) {
		srv, ok := mockServers[providerID]
		if !ok {
			return nil, fmt.Errorf("mock server for %s not found", providerID)
		}
		return openai.NewClient(providerID, providerID, srv.URL, "mock-key", nil), nil
	}

	usageChan := make(chan *domainUsage.UsageEvent, 100)
	breakers := routing.NewCircuitBreakerRegistry(3, routing.DefaultCooldownDuration)
	dataPipeline := pipeline.NewDataPipeline(nil, resolver, providerLookup, nil, usageChan, breakers, nil)

	chatHandler := &gwHandler.PipelineChatHandler{
		Pipeline: dataPipeline,
	}

	mux := http.NewServeMux()
	// Wrap handler with test mock auth middleware that sets context org_id
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), gwMiddleware.ContextKeyOrgID, "org-test-1")
		ctx = context.WithValue(ctx, gwMiddleware.ContextKeyAPIKeyID, "key-test-1")
		chatHandler.ChatCompletions(w, r.WithContext(ctx))
	})

	return dataPipeline, mux
}

func mockOpenAIServer(statusCode int, responseBody string, requestCount *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestCount != nil {
			atomic.AddInt32(requestCount, 1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_, _ = w.Write([]byte(responseBody))
	}))
}

func mockOpenAIStreamServer(statusCode int, streamChunks []string, requestCount *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestCount != nil {
			atomic.AddInt32(requestCount, 1)
		}
		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			_, _ = w.Write([]byte(`{"error":{"message":"upstream error"}}`))
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)

		for _, chunk := range streamChunks {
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

const successOpenAIResponse = `{
  "id": "chatcmpl-mock-123",
  "object": "chat.completion",
  "created": 1677652288,
  "model": "gpt-4o",
  "choices": [{
    "index": 0,
    "message": {
      "role": "assistant",
      "content": "Hello from mock provider!"
    },
    "finish_reason": "stop"
  }],
  "usage": {
    "prompt_tokens": 9,
    "completion_tokens": 12,
    "total_tokens": 21
  }
}`

func TestNonStreamChat_Success(t *testing.T) {
	var count int32
	mockSrv := mockOpenAIServer(200, successOpenAIResponse, &count)
	defer mockSrv.Close()

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 1},
	}
	mockServers := map[string]*httptest.Server{"p1": mockSrv}
	_, handler := setupMockGateway(targets, mockServers)

	reqBody := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(&count) != 1 {
		t.Errorf("expected 1 request to upstream, got %d", count)
	}

	var res map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if res["model"] != "gpt-4o" {
		t.Errorf("expected model gpt-4o, got %v", res["model"])
	}
}

func TestFailover_503_FallsToTarget2(t *testing.T) {
	var c1, c2 int32
	srv1 := mockOpenAIServer(503, `{"error":{"message":"service unavailable"}}`, &c1)
	defer srv1.Close()
	srv2 := mockOpenAIServer(200, successOpenAIResponse, &c2)
	defer srv2.Close()

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 1},
		{ProviderID: "p2", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 2},
	}
	mockServers := map[string]*httptest.Server{"p1": srv1, "p2": srv2}
	_, handler := setupMockGateway(targets, mockServers)

	reqBody := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 after failover, got %d: %s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(&c2) != 1 {
		t.Errorf("expected target 2 to be called once, got %d", c2)
	}
}

func TestNonRetryable_400_NoFailover(t *testing.T) {
	var c1, c2 int32
	srv1 := mockOpenAIServer(400, `{"error":{"message":"bad request parameters"}}`, &c1)
	defer srv1.Close()
	srv2 := mockOpenAIServer(200, successOpenAIResponse, &c2)
	defer srv2.Close()

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 1},
		{ProviderID: "p2", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 2},
	}
	mockServers := map[string]*httptest.Server{"p1": srv1, "p2": srv2}
	_, handler := setupMockGateway(targets, mockServers)

	reqBody := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 without failover, got %d: %s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(&c2) != 0 {
		t.Errorf("target 2 should NOT be called on 400 bad request, got %d", c2)
	}
}

func TestCircuitBreaker_Opens_After_3_Failures(t *testing.T) {
	var c1, c2 int32
	srv1 := mockOpenAIServer(502, `{"error":{"message":"bad gateway"}}`, &c1)
	defer srv1.Close()
	srv2 := mockOpenAIServer(200, successOpenAIResponse, &c2)
	defer srv2.Close()

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 1},
		{ProviderID: "p2", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 2},
	}
	mockServers := map[string]*httptest.Server{"p1": srv1, "p2": srv2}
	pipeline, handler := setupMockGateway(targets, mockServers)

	// Trip circuit breaker manually for p1 (3 failures)
	cb := pipeline.Breakers().Get("p1")
	cb.RecordFailure(502)
	cb.RecordFailure(502)
	cb.RecordFailure(502)

	if cb.IsAvailable() {
		t.Fatalf("circuit breaker for p1 should be open")
	}

	// Make a request — should skip p1 immediately and hit p2
	reqBody := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if atomic.LoadInt32(&c1) != 0 {
		t.Errorf("p1 should have been skipped entirely due to open circuit, but received %d requests", c1)
	}
	if atomic.LoadInt32(&c2) != 1 {
		t.Errorf("p2 should have handled the request, got %d", c2)
	}
}

func TestStream_Failover_BeforeFirstChunk(t *testing.T) {
	var c1, c2 int32
	srv1 := mockOpenAIStreamServer(500, nil, &c1)
	defer srv1.Close()
	srv2 := mockOpenAIStreamServer(200, []string{
		`{"id":"c1","choices":[{"delta":{"content":"Hello"}}]}`,
		`{"id":"c1","choices":[{"delta":{"content":" world"}}]}`,
	}, &c2)
	defer srv2.Close()

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 1},
		{ProviderID: "p2", ModelID: "gpt-4o", UpstreamModel: "gpt-4o", Priority: 2},
	}
	mockServers := map[string]*httptest.Server{"p1": srv1, "p2": srv2}
	_, handler := setupMockGateway(targets, mockServers)

	reqBody := `{"model":"gpt-4o","stream":true,"messages":[{"role":"user","content":"hi"}]}`
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(&c2) != 1 {
		t.Errorf("p2 should have been called for stream failover, got %d", c2)
	}
	bodyStr := rec.Body.String()
	if !bytes.Contains([]byte(bodyStr), []byte("Hello")) || !bytes.Contains([]byte(bodyStr), []byte("[DONE]")) {
		t.Errorf("stream response missing expected content or [DONE]: %s", bodyStr)
	}
}

func TestEmbeddings_Success(t *testing.T) {
	var callCount int32
	embBody := `{"object":"list","data":[{"object":"embedding","embedding":[0.1,0.2,0.3],"index":0}],"model":"text-embedding-3-small","usage":{"prompt_tokens":5,"total_tokens":5}}`
	srv := mockOpenAIServer(200, embBody, &callCount)
	defer srv.Close()

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "text-embedding-3-small", UpstreamModel: "text-embedding-3-small", Priority: 1},
	}

	resolver := routing.NewMemoryResolver()
	resolver.RegisterResolvedRoute(&routing.ResolvedRoute{
		MatchModel: "text-embedding-3-small",
		Strategy:   "explicit",
		Targets:    targets,
	})

	providerLookup := func(providerID string) (provider.Provider, error) {
		return openai.NewClient(providerID, providerID, srv.URL, "mock-key", nil), nil
	}

	dataPipeline := pipeline.NewDataPipeline(nil, resolver, providerLookup, nil, nil, nil, nil)
	chatHandler := &gwHandler.PipelineChatHandler{Pipeline: dataPipeline}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), gwMiddleware.ContextKeyOrgID, "org-test-1")
		chatHandler.Embeddings(w, r.WithContext(ctx))
	})

	reqBody := `{"model":"text-embedding-3-small","input":"Hello RAG World"}`
	req := httptest.NewRequest("POST", "/v1/embeddings", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(&callCount) != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}

	var resp provider.EmbeddingResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal embedding response: %v", err)
	}

	if len(resp.Data) != 1 || len(resp.Data[0].Embedding) != 3 {
		t.Errorf("unexpected embedding response data: %+v", resp)
	}
}
