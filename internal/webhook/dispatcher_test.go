package webhook

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	domainWebhook "github.com/betta-labs/bettagate/internal/domain/webhook"
)

func TestAsyncDispatcher_DeliversWebhookWithSignature(t *testing.T) {
	var mu sync.Mutex
	received := false
	sigHeader := ""

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		received = true
		sigHeader = r.Header.Get("X-BettaGate-Signature")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	}))
	defer server.Close()

	dispatcher := NewAsyncDispatcher()
	dispatcher.RegisterEndpoint(&domainWebhook.WebhookEndpoint{
		ID:       "ep-1",
		Name:     "Test Endpoint",
		URL:      server.URL,
		Secret:   "test-secret-123",
		Events:   []string{"circuit_breaker.tripped"},
		Status:   "active",
	})

	dispatcher.Dispatch(&domainWebhook.WebhookEvent{
		EventType: "circuit_breaker.tripped",
		Data: map[string]any{
			"provider_id": "openai-primary",
		},
	})

	// Wait up to 1s for async worker delivery
	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if !received {
		t.Errorf("expected webhook delivery to be received by test server")
	}
	if sigHeader == "" {
		t.Errorf("expected X-BettaGate-Signature header to be present")
	}
}
