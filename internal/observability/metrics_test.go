package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsRecording(t *testing.T) {
	metrics := NewMetrics()

	provider := "openai"
	model := "gpt-4o"

	metrics.IncActiveRequests(provider, model)
	metrics.RecordRequest(provider, model, "200", "none")
	metrics.ObserveLatency(provider, model, "200", 150.5)
	metrics.ObserveTTFT(provider, model, 45.2)
	metrics.AddTokens(provider, model, "prompt", 120)
	metrics.AddTokens(provider, model, "completion", 50)
	metrics.AddCost(provider, model, "USD", 0.0025)
	metrics.DecActiveRequests(provider, model)

	text := metrics.RenderPrometheusText()

	if !strings.Contains(text, `gateway_requests_total{error_type="none",model="gpt-4o",provider="openai",status_code="200"} 1`) {
		t.Errorf("expected gateway_requests_total metric in text output, got: %s", text)
	}

	if !strings.Contains(text, `gateway_tokens_total{model="gpt-4o",provider="openai",token_type="prompt"} 120`) {
		t.Errorf("expected gateway_tokens_total metric for prompt in text output, got: %s", text)
	}

	if !strings.Contains(text, `gateway_active_requests{model="gpt-4o",provider="openai"} 0`) {
		t.Errorf("expected gateway_active_requests to be 0 after DecActiveRequests, got: %s", text)
	}
}

func TestMetricsHTTPHandler(t *testing.T) {
	metrics := NewMetrics()
	metrics.RecordRequest("anthropic", "claude-3-5-sonnet", "200", "none")

	handler := metrics.HTTPHandler()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/metrics", nil)

	handler(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.StatusCode)
	}

	if !strings.Contains(res.Header.Get("Content-Type"), "text/plain") {
		t.Errorf("expected Content-Type text/plain, got %s", res.Header.Get("Content-Type"))
	}

	body := rec.Body.String()
	if !strings.Contains(body, "gateway_requests_total") {
		t.Errorf("expected body to contain gateway_requests_total, got: %s", body)
	}
}
