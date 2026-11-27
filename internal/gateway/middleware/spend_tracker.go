package middleware

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/redisclient"
	"github.com/redis/go-redis/v9"
)

var spendIncrScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[1]) == 1 then
	redis.call("INCRBYFLOAT", KEYS[1], ARGV[1])
end
return 1
`)

type spendCacheEntry struct {
	amount   float64
	cachedAt time.Time
}

// SpendTracker caches monthly spend counters (in Redis when configured, plus a
// short-TTL in-process L1 cache) so QuotaMiddleware never runs per-request
// PostgreSQL SUM() aggregations on the hot path.
type SpendTracker struct {
	redisClient *redisclient.Client
	ttl         time.Duration

	mu    sync.Mutex
	local map[string]spendCacheEntry
}

// NewSpendTracker creates a SpendTracker with an optional Redis backend.
func NewSpendTracker(client *redisclient.Client, ttl time.Duration) *SpendTracker {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &SpendTracker{
		redisClient: client,
		ttl:         ttl,
		local:       make(map[string]spendCacheEntry),
	}
}

func spendKey(month, scope, id string) string {
	return fmt.Sprintf("bettagate:spend:%s:%s:%s", month, scope, id)
}

// GetSpend returns the current month's spend for (scope, id), checking L1 ->
// Redis -> fallback loaderFn (PostgreSQL) on cache miss.
func (s *SpendTracker) GetSpend(ctx context.Context, scope, id string, loader func(ctx context.Context) (float64, error)) (float64, error) {
	if s == nil || id == "" {
		if loader != nil {
			return loader(ctx)
		}
		return 0, nil
	}

	month := time.Now().UTC().Format("2006-01")
	key := spendKey(month, scope, id)

	// 1. L1 local short-TTL cache
	s.mu.Lock()
	if e, ok := s.local[key]; ok && time.Since(e.cachedAt) < 5*time.Second {
		s.mu.Unlock()
		return e.amount, nil
	}
	s.mu.Unlock()

	// 2. Shared Redis counter
	if rdb := s.redisClient.Raw(); rdb != nil {
		rctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		val, err := rdb.Get(rctx, key).Result()
		cancel()
		if err == nil {
			if f, parseErr := strconv.ParseFloat(val, 64); parseErr == nil {
				s.mu.Lock()
				s.local[key] = spendCacheEntry{amount: f, cachedAt: time.Now()}
				s.mu.Unlock()
				return f, nil
			}
		}
	}

	// 3. Cold miss -> query PostgreSQL once and seed Redis + L1
	if loader == nil {
		return 0, nil
	}
	amount, err := loader(ctx)
	if err != nil {
		return 0, err
	}

	s.mu.Lock()
	s.local[key] = spendCacheEntry{amount: amount, cachedAt: time.Now()}
	s.mu.Unlock()

	if rdb := s.redisClient.Raw(); rdb != nil {
		rctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		_ = rdb.Set(rctx, key, strconv.FormatFloat(amount, 'f', 8, 64), s.ttl).Err()
		cancel()
	}
	return amount, nil
}

// AddSpend increments cached spend counters immediately when a UsageEvent with
// cost accrues, keeping budget enforcement synchronized across pods without
// re-querying PostgreSQL.
func (s *SpendTracker) AddSpend(ctx context.Context, scope, id string, delta float64) {
	if s == nil || id == "" || delta <= 0 {
		return
	}
	month := time.Now().UTC().Format("2006-01")
	key := spendKey(month, scope, id)

	s.mu.Lock()
	if e, ok := s.local[key]; ok {
		e.amount += delta
		e.cachedAt = time.Now()
		s.local[key] = e
	}
	s.mu.Unlock()

	if rdb := s.redisClient.Raw(); rdb != nil {
		rctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		_, _ = spendIncrScript.Run(rctx, rdb, []string{key}, strconv.FormatFloat(delta, 'f', 8, 64)).Result()
		cancel()
	}
}
