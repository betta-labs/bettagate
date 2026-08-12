package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimitMiddleware_AllowsWithinLimit(t *testing.T) {
	limiter := NewMemoryRateLimiter(5)
	mw := RateLimitMiddleware(limiter)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw(next)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("POST", "/v1/chat/completions", nil)
		ctx := context.WithValue(req.Context(), ContextKeyAPIKeyID, "key-test-1")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req.WithContext(ctx))

		if rec.Code != http.StatusOK {
			t.Errorf("request %d expected status 200, got %d", i+1, rec.Code)
		}
	}
}

func TestRateLimitMiddleware_BlocksExceedingLimit(t *testing.T) {
	limiter := NewMemoryRateLimiter(2)
	mw := RateLimitMiddleware(limiter)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw(next)

	req := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	ctx := context.WithValue(req.Context(), ContextKeyAPIKeyID, "key-test-limit")

	// Request 1: OK
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req.WithContext(ctx))
	if rec1.Code != http.StatusOK {
		t.Errorf("req 1 expected 200, got %d", rec1.Code)
	}

	// Request 2: OK
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req.WithContext(ctx))
	if rec2.Code != http.StatusOK {
		t.Errorf("req 2 expected 200, got %d", rec2.Code)
	}

	// Request 3: 429 Too Many Requests
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req.WithContext(ctx))
	if rec3.Code != http.StatusTooManyRequests {
		t.Errorf("req 3 expected 429 Too Many Requests, got %d", rec3.Code)
	}
}
