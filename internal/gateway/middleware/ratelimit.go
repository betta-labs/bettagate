package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type RateLimiter interface {
	Limit() int
	Allow(key string) (allowed bool, remaining int, resetIn time.Duration)
}

type rateWindow struct {
	mu           sync.Mutex
	requestTimes []time.Time
}

func (w *rateWindow) allow(limit int, now time.Time) (bool, int, time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()

	windowStart := now.Add(-1 * time.Minute)
	// Prune timestamps older than 1 minute
	valid := make([]time.Time, 0, len(w.requestTimes))
	for _, t := range w.requestTimes {
		if t.After(windowStart) {
			valid = append(valid, t)
		}
	}
	w.requestTimes = valid

	if limit > 0 && len(w.requestTimes) >= limit {
		resetIn := time.Minute - now.Sub(w.requestTimes[0])
		if resetIn < 0 {
			resetIn = time.Second
		}
		return false, 0, resetIn
	}

	w.requestTimes = append(w.requestTimes, now)
	remaining := limit - len(w.requestTimes)
	if remaining < 0 {
		remaining = 0
	}
	return true, remaining, 60 * time.Second
}

// MemoryRateLimiter manages sliding window rate limits per key in memory.
type MemoryRateLimiter struct {
	mu       sync.RWMutex
	rpmLimit int
	windows  map[string]*rateWindow
}

func NewMemoryRateLimiter(rpmLimit int) *MemoryRateLimiter {
	return &MemoryRateLimiter{
		rpmLimit: rpmLimit,
		windows:  make(map[string]*rateWindow),
	}
}

func (l *MemoryRateLimiter) Limit() int {
	return l.rpmLimit
}

func (l *MemoryRateLimiter) getWindow(key string) *rateWindow {
	l.mu.RLock()
	w, ok := l.windows[key]
	l.mu.RUnlock()
	if ok {
		return w
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok = l.windows[key]
	if !ok {
		w = &rateWindow{}
		l.windows[key] = w
	}
	return w
}

func (l *MemoryRateLimiter) Allow(key string) (bool, int, time.Duration) {
	win := l.getWindow(key)
	return win.allow(l.rpmLimit, time.Now())
}

// RateLimitMiddleware enforces Requests Per Minute (RPM) limits per API Key / Org.
func RateLimitMiddleware(limiter RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limiter == nil || limiter.Limit() <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			key := APIKeyIDFromContext(r.Context())
			if key == "" {
				key = OrgIDFromContext(r.Context())
			}
			if key == "" {
				key = "global"
			}

			allowed, remaining, resetDuration := limiter.Allow(key)

			w.Header().Set("X-RateLimit-Limit-Requests", fmt.Sprintf("%d", limiter.Limit()))
			w.Header().Set("X-RateLimit-Remaining-Requests", fmt.Sprintf("%d", remaining))
			w.Header().Set("X-RateLimit-Reset-Requests", fmt.Sprintf("%ds", int(resetDuration.Seconds())))

			if !allowed {
				notifyBlockObserver(r, "rate_limit_exceeded")
				normalize.WriteGatewayError(w, r, normalize.ErrRateLimitExceeded)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
