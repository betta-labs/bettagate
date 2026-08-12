package routing

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   bool
	}{
		{http.StatusOK, false},
		{http.StatusBadRequest, false},
		{http.StatusUnauthorized, false},
		{http.StatusForbidden, false},
		{http.StatusNotFound, false},
		{http.StatusRequestTimeout, true},
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusServiceUnavailable, true},
		{http.StatusGatewayTimeout, true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("status_%d", tt.statusCode), func(t *testing.T) {
			got := IsRetryable(tt.statusCode)
			if got != tt.expected {
				t.Errorf("IsRetryable(%d) = %v; want %v", tt.statusCode, got, tt.expected)
			}
		})
	}
}

func TestIsFailoverable(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   bool
	}{
		{http.StatusOK, false},
		{http.StatusBadRequest, false},
		{http.StatusUnauthorized, true}, // 401 is failoverable to next target
		{http.StatusForbidden, false},
		{http.StatusNotFound, false},
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("status_%d", tt.statusCode), func(t *testing.T) {
			got := IsFailoverable(tt.statusCode)
			if got != tt.expected {
				t.Errorf("IsFailoverable(%d) = %v; want %v", tt.statusCode, got, tt.expected)
			}
		})
	}
}

func TestExtractStatusCode(t *testing.T) {
	if got := ExtractStatusCode(nil); got != http.StatusOK {
		t.Errorf("ExtractStatusCode(nil) = %d; want %d", got, http.StatusOK)
	}

	gwErr := normalize.NewGatewayError(http.StatusTooManyRequests, "rate_limit", "exceeded", "too many reqs", nil)
	if got := ExtractStatusCode(gwErr); got != http.StatusTooManyRequests {
		t.Errorf("ExtractStatusCode(gwErr) = %d; want %d", got, http.StatusTooManyRequests)
	}

	untypedErr := fmt.Errorf("connection reset by peer")
	if got := ExtractStatusCode(untypedErr); got != http.StatusInternalServerError {
		t.Errorf("ExtractStatusCode(untypedErr) = %d; want %d", got, http.StatusInternalServerError)
	}
}

func TestBackoffDelay(t *testing.T) {
	// Test Retry-After header override
	delayHeader := BackoffDelay(0, "2")
	if delayHeader != 2*time.Second {
		t.Errorf("BackoffDelay with Retry-After: 2 = %v; want 2s", delayHeader)
	}

	// Retry-After too large (>3s) fallback to exponential
	delayHeaderLarge := BackoffDelay(0, "10")
	if delayHeaderLarge > DefaultMaxDelay {
		t.Errorf("BackoffDelay with large Retry-After should be capped, got %v", delayHeaderLarge)
	}

	// Exponential backoff bounds check
	d0 := BackoffDelay(0, "")
	if d0 < DefaultBaseDelay/2 || d0 > DefaultBaseDelay {
		t.Errorf("BackoffDelay(0) out of bounds: %v", d0)
	}

	d5 := BackoffDelay(5, "")
	if d5 > DefaultMaxDelay {
		t.Errorf("BackoffDelay(5) exceeded max delay: %v > %v", d5, DefaultMaxDelay)
	}
}
