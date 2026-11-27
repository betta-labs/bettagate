package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/redisclient"
	"github.com/redis/go-redis/v9"
)

// ────────────────────────────────────────────────────────────────
// Per-key token usage carrier (for TPM accounting)
// ────────────────────────────────────────────────────────────────

// TokenUsage is a mutable per-request token counter. The KeyLimits middleware
// attaches it to the request context before the pipeline runs; the pipeline
// records actual upstream token counts into it as usage becomes known
// (non-stream: after execution; stream: after final usage chunk). The
// middleware reads the accumulated total after the handler returns and adds
// it to the key's TPM sliding window.
//
// This follows "Usage Before Governance": TPM windows are fed by *actual*
// upstream usage when available. When usage is unavailable the window simply
// records 0 for that request — we never invent token counts.
type TokenUsage struct {
	mu    sync.Mutex
	Total int
}

// Add accumulates actual tokens used by the request.
func (t *TokenUsage) Add(n int) {
	if t == nil || n <= 0 {
		return
	}
	t.mu.Lock()
	t.Total += n
	t.mu.Unlock()
}

// Get returns the accumulated token count.
func (t *TokenUsage) Get() int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Total
}

// ContextKeyTokenUsage is the context key for the per-request TokenUsage.
const ContextKeyTokenUsage contextKey = "token_usage"

// TokenUsageFromContext returns the mutable per-request token counter, or nil.
func TokenUsageFromContext(ctx context.Context) *TokenUsage {
	v, _ := ctx.Value(ContextKeyTokenUsage).(*TokenUsage)
	return v
}

// RecordTokens records actual token usage onto the request-scoped counter
// (called by the data pipeline after usage is known).
func RecordTokens(ctx context.Context, tokens int) {
	if usage := TokenUsageFromContext(ctx); usage != nil {
		usage.Add(tokens)
	}
}

// ────────────────────────────────────────────────────────────────
// Sliding window bookkeeping (tokens, per key — local fallback)
// ────────────────────────────────────────────────────────────────

type tokenSample struct {
	at     time.Time
	tokens int
}

type tokenWindow struct {
	mu      sync.Mutex
	samples []tokenSample
}

func (w *tokenWindow) sumAndPrune(now time.Time) int {
	windowStart := now.Add(-1 * time.Minute)
	valid := w.samples[:0]
	total := 0
	for _, s := range w.samples {
		if s.at.After(windowStart) {
			valid = append(valid, s)
			total += s.tokens
		}
	}
	w.samples = valid
	return total
}

func (w *tokenWindow) record(now time.Time, tokens int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sumAndPrune(now)
	w.samples = append(w.samples, tokenSample{at: now, tokens: tokens})
}

func (w *tokenWindow) total(now time.Time) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sumAndPrune(now)
}

// ────────────────────────────────────────────────────────────────
// Atomic Redis Lua scripts for multi-replica KeyLimits
// ────────────────────────────────────────────────────────────────

var (
	keyIncrExpireScript = redis.NewScript(`
local current = redis.call("INCRBY", KEYS[1], tonumber(ARGV[1]))
if current == tonumber(ARGV[1]) then
	redis.call("EXPIRE", KEYS[1], tonumber(ARGV[2]))
end
return current
`)

	concAcquireScript = redis.NewScript(`
local cur = tonumber(redis.call("GET", KEYS[1]) or "0")
if cur >= tonumber(ARGV[1]) then
	return 0
end
local nextVal = redis.call("INCR", KEYS[1])
redis.call("EXPIRE", KEYS[1], tonumber(ARGV[2]))
return 1
`)

	concReleaseScript = redis.NewScript(`
local cur = tonumber(redis.call("GET", KEYS[1]) or "0")
if cur > 1 then
	return redis.call("DECR", KEYS[1])
end
redis.call("DEL", KEYS[1])
return 0
`)
)

const (
	keyLimitRedisTimeout = 150 * time.Millisecond
	concLeaseSeconds     = 300 // matches gateway WriteTimeout so crashed pods self-heal
)

// KeyLimits enforces the per-API-key governance limits declared on the key
// entity itself (TokenHub-style project key governance, LiteLLM-style TPM):
//
//   - RPMLimit       — requests per minute (per key ID)
//   - TPMLimit       — tokens per minute fed by ACTUAL upstream usage
//   - MaxConcurrency — in-flight request cap with TTL-leased distributed slots
//
// When a pooled *redisclient.Client is provided, all three dimensions are
// enforced atomically across gateway replicas via Lua scripts, degrading
// gracefully to local in-memory windows if Redis is unreachable.
type KeyLimits struct {
	redisClient *redisclient.Client

	mu       sync.Mutex
	tpm      map[string]*tokenWindow
	rpm      map[string]*rateWindow
	inFlight map[string]*int64
}

func NewKeyLimits() *KeyLimits {
	return &KeyLimits{
		tpm:      make(map[string]*tokenWindow),
		rpm:      make(map[string]*rateWindow),
		inFlight: make(map[string]*int64),
	}
}

// NewKeyLimitsWithRedis constructs a distributed KeyLimits backed by Redis
// with automatic graceful in-memory fallback.
func NewKeyLimitsWithRedis(client *redisclient.Client) *KeyLimits {
	kl := NewKeyLimits()
	kl.redisClient = client
	return kl
}

func (l *KeyLimits) tokenWindow(key string) *tokenWindow {
	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok := l.tpm[key]
	if !ok {
		w = &tokenWindow{}
		l.tpm[key] = w
	}
	return w
}

func (l *KeyLimits) requestWindow(key string) *rateWindow {
	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok := l.rpm[key]
	if !ok {
		w = &rateWindow{}
		l.rpm[key] = w
	}
	return w
}

func (l *KeyLimits) counter(key string) *int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.inFlight[key]
	if !ok {
		v := int64(0)
		c = &v
		l.inFlight[key] = c
	}
	return c
}

func (l *KeyLimits) checkRPM(keyID string, limit int, now time.Time) bool {
	if rdb := l.redisClient.Raw(); rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), keyLimitRedisTimeout)
		defer cancel()
		minuteKey := fmt.Sprintf("bettagate:keylimit:rpm:%s:%d", keyID, now.Unix()/60)
		count, err := keyIncrExpireScript.Run(ctx, rdb, []string{minuteKey}, 1, 120).Int()
		if err == nil {
			return count <= limit
		}
	}
	allowed, _, _ := l.requestWindow(keyID).allow(limit, now)
	return allowed
}

func (l *KeyLimits) currentTPM(keyID string, now time.Time) int {
	if rdb := l.redisClient.Raw(); rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), keyLimitRedisTimeout)
		defer cancel()
		curMin := now.Unix() / 60
		prevKey := fmt.Sprintf("bettagate:keylimit:tpm:%s:%d", keyID, curMin-1)
		currKey := fmt.Sprintf("bettagate:keylimit:tpm:%s:%d", keyID, curMin)
		vals, err := rdb.MGet(ctx, prevKey, currKey).Result()
		if err == nil && len(vals) == 2 {
			prevCount := parseRedisInt(vals[0])
			currCount := parseRedisInt(vals[1])
			// Approximate sliding 60s window weight from previous bucket.
			weight := float64(60-now.Second()) / 60.0
			return int(float64(prevCount)*weight) + currCount
		}
	}
	return l.tokenWindow(keyID).total(now)
}

func (l *KeyLimits) recordTPM(keyID string, tokens int, now time.Time) {
	if tokens <= 0 {
		return
	}
	if rdb := l.redisClient.Raw(); rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), keyLimitRedisTimeout)
		defer cancel()
		minuteKey := fmt.Sprintf("bettagate:keylimit:tpm:%s:%d", keyID, now.Unix()/60)
		if _, err := keyIncrExpireScript.Run(ctx, rdb, []string{minuteKey}, tokens, 120).Result(); err == nil {
			return
		}
	}
	l.tokenWindow(keyID).record(now, tokens)
}

func (l *KeyLimits) acquireConcurrency(keyID string, maxConc int) (acquired bool, usedRedis bool) {
	if rdb := l.redisClient.Raw(); rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), keyLimitRedisTimeout)
		defer cancel()
		concKey := fmt.Sprintf("bettagate:keylimit:conc:%s", keyID)
		ok, err := concAcquireScript.Run(ctx, rdb, []string{concKey}, maxConc, concLeaseSeconds).Int()
		if err == nil {
			return ok == 1, true
		}
	}

	counter := l.counter(keyID)
	for {
		cur := atomic.LoadInt64(counter)
		if cur >= int64(maxConc) {
			return false, false
		}
		if atomic.CompareAndSwapInt64(counter, cur, cur+1) {
			return true, false
		}
	}
}

func (l *KeyLimits) releaseConcurrency(keyID string, usedRedis bool) {
	if usedRedis {
		if rdb := l.redisClient.Raw(); rdb != nil {
			ctx, cancel := context.WithTimeout(context.Background(), keyLimitRedisTimeout)
			defer cancel()
			concKey := fmt.Sprintf("bettagate:keylimit:conc:%s", keyID)
			_, _ = concReleaseScript.Run(ctx, rdb, []string{concKey}).Result()
			return
		}
	}
	atomic.AddInt64(l.counter(keyID), -1)
}

func parseRedisInt(v any) int {
	if v == nil {
		return 0
	}
	s, ok := v.(string)
	if !ok {
		return 0
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}

// KeyLimitsMiddleware enforces per-key RPM / TPM / concurrency limits.
//
// Middleware order: auth → global rate limit → ** key limits ** → quota → guardrail.
func KeyLimitsMiddleware(limits *KeyLimits) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limits == nil {
				next.ServeHTTP(w, r)
				return
			}

			apiKey := APIKeyFromContext(r.Context())
			if apiKey == nil || apiKey.ID == "" {
				// Unauthenticated (dev) traffic: no per-key limits apply.
				next.ServeHTTP(w, r)
				return
			}

			now := time.Now()
			keyID := apiKey.ID

			// ── 1. Per-key RPM ──
			if apiKey.RPMLimit != nil && *apiKey.RPMLimit > 0 {
				if !limits.checkRPM(keyID, *apiKey.RPMLimit, now) {
					notifyBlockObserver(r, "rate_limit_exceeded")
					w.Header().Set("X-RateLimit-Limit-Requests", itoa(*apiKey.RPMLimit))
					w.Header().Set("X-RateLimit-Reset-Requests", "60s")
					normalize.WriteGatewayError(w, r, normalize.ErrRateLimitExceeded)
					return
				}
			}

			// ── 2. Per-key TPM (pre-check against actual-usage window) ──
			var tpmLimit int
			if apiKey.TPMLimit != nil && *apiKey.TPMLimit > 0 {
				tpmLimit = *apiKey.TPMLimit
				if used := limits.currentTPM(keyID, now); used >= tpmLimit {
					notifyBlockObserver(r, "rate_limit_exceeded")
					w.Header().Set("X-RateLimit-Limit-Tokens", itoa(tpmLimit))
					w.Header().Set("X-RateLimit-Reset-Tokens", "60s")
					normalize.WriteGatewayError(w, r, normalize.NewGatewayError(
						http.StatusTooManyRequests, "rate_limit_error", "token_limit_exceeded",
						"Token-per-minute limit exceeded for this API key. Please retry after the window resets.", nil))
					return
				}
			}

			// ── 3. Per-key concurrency ──
			if apiKey.MaxConcurrency != nil && *apiKey.MaxConcurrency > 0 {
				ok, usedRedis := limits.acquireConcurrency(keyID, *apiKey.MaxConcurrency)
				if !ok {
					notifyBlockObserver(r, "concurrency_exceeded")
					normalize.WriteGatewayError(w, r, normalize.NewGatewayError(
						http.StatusTooManyRequests, "rate_limit_error", "concurrency_limit",
						"Concurrency limit exceeded for this API key. Retry when in-flight requests complete.", nil))
					return
				}
				defer limits.releaseConcurrency(keyID, usedRedis)
			}

			// ── 4. Attach token-usage carrier for post-call TPM accounting ──
			var usage *TokenUsage
			if tpmLimit > 0 {
				usage = &TokenUsage{}
			}
			ctx := context.WithValue(r.Context(), ContextKeyTokenUsage, usage)
			next.ServeHTTP(w, r.WithContext(ctx))

			// ── 5. Record actual tokens into the TPM window ──
			if tpmLimit > 0 && usage != nil {
				if total := usage.Get(); total > 0 {
					limits.recordTPM(keyID, total, time.Now())
				}
			}
		})
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
