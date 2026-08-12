package normalize

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/observability/logger"
)

func TestWriteGatewayError(t *testing.T) {
	internalErr := errors.New("sql: connection timeout to db_master:5432")
	gwErr := ErrNoHealthyUpstream.WithCause(internalErr).WithParam("model")

	req := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	ctx := context.WithValue(req.Context(), logger.RequestIDKey, "req-test-uuid-999")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	WriteGatewayError(rec, req, gwErr)

	res := rec.Result()
	if res.StatusCode != http.StatusBadGateway {
		t.Errorf("expected status 502 BadGateway, got %d", res.StatusCode)
	}

	if res.Header.Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", res.Header.Get("Content-Type"))
	}

	if res.Header.Get("X-Request-ID") != "req-test-uuid-999" {
		t.Errorf("expected X-Request-ID header req-test-uuid-999, got %s", res.Header.Get("X-Request-ID"))
	}

	var resp ErrorResponse
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	if resp.Error.Type != "upstream_error" {
		t.Errorf("expected error type upstream_error, got %s", resp.Error.Type)
	}

	if resp.Error.Code != "no_healthy_upstream" {
		t.Errorf("expected error code no_healthy_upstream, got %s", resp.Error.Code)
	}

	if resp.Error.Param == nil || *resp.Error.Param != "model" {
		t.Errorf("expected error param model, got %v", resp.Error.Param)
	}

	if resp.RequestID != "req-test-uuid-999" {
		t.Errorf("expected request_id req-test-uuid-999, got %s", resp.RequestID)
	}

	// SECURITY TEST: Ensure internal cause is NOT leaked to external client
	bodyStr := rec.Body.String()
	if strings.Contains(bodyStr, "sql: connection timeout") {
		t.Fatalf("SECURITY VIOLATION: internal cause error was leaked in API response: %s", bodyStr)
	}
}

func TestWriteError(t *testing.T) {
	req := httptest.NewRequest("GET", "/v1/models", nil)
	req.Header.Set("X-Request-ID", "req-header-123")

	rec := httptest.NewRecorder()
	WriteError(rec, req, http.StatusUnauthorized, "authentication_error", "Invalid API key provided", "invalid_api_key")

	res := rec.Result()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", res.StatusCode)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if resp.Error.Code != "invalid_api_key" {
		t.Errorf("expected code invalid_api_key, got %s", resp.Error.Code)
	}

	if resp.RequestID != "req-header-123" {
		t.Errorf("expected request_id req-header-123, got %s", resp.RequestID)
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	payload := map[string]string{"status": "ok"}
	WriteJSON(rec, http.StatusOK, payload)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", rec.Header().Get("Content-Type"))
	}
}
