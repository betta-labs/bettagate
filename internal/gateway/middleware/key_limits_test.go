package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/betta-labs/bettagate/internal/domain/apikey"
	"github.com/stretchr/testify/assert"
)

func TestKeyLimitsMiddleware(t *testing.T) {
	kl := NewKeyLimits()
	mw := KeyLimitsMiddleware(kl)

	t.Run("RPM Limit", func(t *testing.T) {
		rpm := 1
		key := &apikey.APIKey{
			ID:       "test-key",
			RPMLimit: &rpm,
		}

		ctx := WithAPIKey(context.Background(), key)
		req := httptest.NewRequest("POST", "/v1/chat/completions", nil).WithContext(ctx)

		// First request should pass
		rr := httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)

		// Second request should fail (RPM=1)
		rr = httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(rr, req)
		assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	})

	t.Run("Concurrency Limit", func(t *testing.T) {
		maxConc := 1
		key := &apikey.APIKey{
			ID:             "concurrency-key",
			MaxConcurrency: &maxConc,
		}

		ctx := WithAPIKey(context.Background(), key)
		req := httptest.NewRequest("POST", "/v1/chat/completions", nil).WithContext(ctx)

		done := make(chan bool)
		started := make(chan bool)
		go func() {
			rr := httptest.NewRecorder()
			mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				started <- true
				w.WriteHeader(http.StatusOK)
				<-done // Hold the request
			})).ServeHTTP(rr, req)
		}()

		<-started
		time.Sleep(10 * time.Millisecond)

		// Second request should fail with concurrency limit
		rr := httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(rr, req)
		assert.Equal(t, http.StatusTooManyRequests, rr.Code)

		done <- true
	})

	t.Run("TPM Limit", func(t *testing.T) {
		tpm := 100
		key := &apikey.APIKey{
			ID:       "tpm-key",
			TPMLimit: &tpm,
		}

		ctx := WithAPIKey(context.Background(), key)
		req := httptest.NewRequest("POST", "/v1/chat/completions", nil).WithContext(ctx)

		// First request consumes 120 actual tokens
		rr := httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			RecordTokens(r.Context(), 120)
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)

		// Second request exceeds TPM=100 and is blocked
		rr2 := httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(rr2, req)
		assert.Equal(t, http.StatusTooManyRequests, rr2.Code)
	})
}
