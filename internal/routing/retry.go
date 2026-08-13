package routing

import (
	"errors"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

const (
	DefaultBaseDelay  = 300 * time.Millisecond
	DefaultMaxDelay   = 2000 * time.Millisecond
	DefaultMaxRetries = 2
)

// IsRetryable determines whether an HTTP status code represents a transient error
// that should trigger a retry attempt on the SAME upstream target.
//
// 408 (Request Timeout), 429 (Rate Limit), 500, 502, 503, 504 are retryable.
// 400, 401, 403, 404, 413 are permanent errors and MUST NOT be retried on the same target.
func IsRetryable(statusCode int) bool {
	switch statusCode {
	case http.StatusRequestTimeout, // 408
		http.StatusTooManyRequests,     // 429
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout:      // 504
		return true
	default:
		return false
	}
}

// IsFailoverable determines whether an error status should trigger advancing
// to the NEXT target in the route's targets list.
//
// All retryable errors are failoverable. 401 (Unauthorized) is also failoverable
// because a bad provider credential on Target A should failover to Target B.
func IsFailoverable(statusCode int) bool {
	if IsRetryable(statusCode) {
		return true
	}
	return statusCode == http.StatusUnauthorized
}

// ExtractStatusCode inspects an error (e.g. *normalize.GatewayError) and returns its HTTP status.
// If the error is nil, returns 200. If status is unknown, defaults to 500.
func ExtractStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}
	var gwErr *normalize.GatewayError
	if errors.As(err, &gwErr) {
		if gwErr.HTTPStatus > 0 {
			return gwErr.HTTPStatus
		}
	}
	return http.StatusInternalServerError
}

// BackoffDelay calculates the delay duration before retrying an upstream call.
//
// If retryAfterStr is provided (from HTTP Retry-After header) and is <= 3s, it takes precedence.
// Otherwise, it computes Exponential Backoff with Full Jitter:
//
//	delay = min(MaxDelay, BaseDelay * 2^attempt) * (0.5 + 0.5 * rand)
func BackoffDelay(attempt int, retryAfterStr string) time.Duration {
	if retryAfterStr != "" {
		if secs, err := strconv.Atoi(retryAfterStr); err == nil && secs > 0 && secs <= 3 {
			return time.Duration(secs) * time.Second
		}
	}

	if attempt < 0 {
		attempt = 0
	}

	// Exponential factor: 2^attempt
	multiplier := 1 << attempt
	if multiplier > 32 {
		multiplier = 32
	}

	calculated := DefaultBaseDelay * time.Duration(multiplier)
	if calculated > DefaultMaxDelay {
		calculated = DefaultMaxDelay
	}

	// Full Jitter: scale between 50% and 100% of calculated backoff
	jitterFactor := 0.5 + 0.5*rand.Float64()
	return time.Duration(float64(calculated) * jitterFactor)
}
