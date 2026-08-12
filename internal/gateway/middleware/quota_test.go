package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQuotaMiddleware_SoftAndHardLimits(t *testing.T) {
	budget := 100.0
	softRatio := 0.80

	var currentSpend float64

	getter := func(orgID string) (*float64, *float64, float64, error) {
		return &budget, &softRatio, currentSpend, nil
	}

	mw := QuotaMiddleware(getter)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw(next)

	// Scenario 1: Normal spend ($50 / $100) -> 200 OK, no warning header
	currentSpend = 50.0
	req1 := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	ctx1 := context.WithValue(req1.Context(), ContextKeyOrgID, "org-1")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1.WithContext(ctx1))

	if rec1.Code != http.StatusOK {
		t.Errorf("req1 expected 200, got %d", rec1.Code)
	}
	if rec1.Header().Get("X-Budget-Warning") != "" {
		t.Errorf("req1 unexpected budget warning header")
	}

	// Scenario 2: Soft Limit spend ($85 / $100) -> 200 OK with X-Budget-Warning header
	currentSpend = 85.0
	req2 := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	ctx2 := context.WithValue(req2.Context(), ContextKeyOrgID, "org-1")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2.WithContext(ctx2))

	if rec2.Code != http.StatusOK {
		t.Errorf("req2 expected 200, got %d", rec2.Code)
	}
	if rec2.Header().Get("X-Budget-Warning") == "" {
		t.Errorf("req2 missing expected X-Budget-Warning header")
	}

	// Scenario 3: Hard Limit spend ($105 / $100) -> 429 Too Many Requests (budget_exceeded)
	currentSpend = 105.0
	req3 := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	ctx3 := context.WithValue(req3.Context(), ContextKeyOrgID, "org-1")
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3.WithContext(ctx3))

	if rec3.Code != http.StatusTooManyRequests {
		t.Errorf("req3 expected 429 Too Many Requests, got %d", rec3.Code)
	}
}
