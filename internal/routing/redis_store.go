package routing

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/betta-labs/bettagate/internal/redisclient"
	"github.com/redis/go-redis/v9"
)

var rpmIncrScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
	redis.call("EXPIRE", KEYS[1], tonumber(ARGV[1]))
end
return current
`)

const redisOpTimeout = 200 * time.Millisecond

// RedisDistributedStore manages distributed rate limits, circuit breaker state,
// provider health markers, and latency samples in Redis via pooled go-redis/v9.
type RedisDistributedStore struct {
	client   *redisclient.Client
	rpmLimit int
}

var _ CircuitStateStore = (*RedisDistributedStore)(nil)
var _ HealthStateStore = (*RedisDistributedStore)(nil)
var _ LatencyStore = (*RedisDistributedStore)(nil)

func NewRedisDistributedStore(redisAddr string, rpmLimit int) *RedisDistributedStore {
	return NewRedisDistributedStoreWithClient(redisclient.NewClient(redisAddr), rpmLimit)
}

func NewRedisDistributedStoreWithClient(client *redisclient.Client, rpmLimit int) *RedisDistributedStore {
	return &RedisDistributedStore{
		client:   client,
		rpmLimit: rpmLimit,
	}
}

func (s *RedisDistributedStore) Client() *redisclient.Client {
	return s.client
}

func (s *RedisDistributedStore) Limit() int {
	return s.rpmLimit
}

func (s *RedisDistributedStore) Allow(key string) (bool, int, time.Duration) {
	rdb := s.client.Raw()
	if rdb == nil {
		return true, s.rpmLimit, 60 * time.Second
	}

	now := time.Now()
	minuteKey := fmt.Sprintf("bettagate:ratelimit:rpm:%s:%d", key, now.Unix()/60)

	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	count, err := rpmIncrScript.Run(ctx, rdb, []string{minuteKey}, 120).Int()
	if err != nil {
		// Graceful fallback on Redis failure: fail open so gateway stays available
		return true, s.rpmLimit, 60 * time.Second
	}

	remaining := s.rpmLimit - count
	if remaining < 0 {
		remaining = 0
	}

	resetIn := time.Duration(60-now.Second()) * time.Second
	if resetIn <= 0 {
		resetIn = time.Second
	}

	return count <= s.rpmLimit, remaining, resetIn
}

// SetCircuitCooldown records an upstream provider cooldown in Redis.
func (s *RedisDistributedStore) SetCircuitCooldown(providerID string, durationSeconds int) error {
	rdb := s.client.Raw()
	if rdb == nil {
		return nil
	}
	if durationSeconds <= 0 {
		durationSeconds = 60
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	return rdb.Set(ctx, key, "open", time.Duration(durationSeconds)*time.Second).Err()
}

// IsCircuitOpen implements CircuitStateStore: the circuit is open while the
// cooldown key exists. On Redis failure it returns false so local state wins.
func (s *RedisDistributedStore) IsCircuitOpen(providerID string) bool {
	return s.IsCircuitInCooldown(providerID)
}

// RecordCircuitOpen implements CircuitStateStore by persisting the open state
// with a TTL equal to the cooldown window.
func (s *RedisDistributedStore) RecordCircuitOpen(providerID string, cooldown time.Duration) {
	_ = s.SetCircuitCooldown(providerID, int(cooldown.Seconds()))
}

// ResetCircuit implements CircuitStateStore by clearing the shared open state.
func (s *RedisDistributedStore) ResetCircuit(providerID string) {
	rdb := s.client.Raw()
	if rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	_ = rdb.Del(ctx, key).Err()
}

// IsCircuitInCooldown checks if provider is currently circuit-broken in Redis.
func (s *RedisDistributedStore) IsCircuitInCooldown(providerID string) bool {
	rdb := s.client.Raw()
	if rdb == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	n, err := rdb.Exists(ctx, key).Result()
	return err == nil && n > 0
}

// SetProviderHealth implements HealthStateStore: healthy clears the shared
// down-marker; unhealthy persists it with a TTL.
func (s *RedisDistributedStore) SetProviderHealth(providerID string, healthy bool, ttl time.Duration) {
	rdb := s.client.Raw()
	if rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:health:%s", providerID)
	if healthy {
		_ = rdb.Del(ctx, key).Err()
		return
	}
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	_ = rdb.Set(ctx, key, "down", ttl).Err()
}

// IsProviderHealthDown implements HealthStateStore.
func (s *RedisDistributedStore) IsProviderHealthDown(providerID string) bool {
	rdb := s.client.Raw()
	if rdb == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:health:%s", providerID)
	n, err := rdb.Exists(ctx, key).Result()
	return err == nil && n > 0
}

// RecordLatency records a request latency sample for a provider in Redis.
func (s *RedisDistributedStore) RecordLatency(providerID string, latency time.Duration) {
	rdb := s.client.Raw()
	if rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:latency:%s", providerID)
	pipe := rdb.Pipeline()
	pipe.LPush(ctx, key, latency.Milliseconds())
	pipe.LTrim(ctx, key, 0, 9)
	pipe.Expire(ctx, key, time.Hour)
	_, _ = pipe.Exec(ctx)
}

// GetLatencyEMA returns the average recent latency for a provider from Redis.
func (s *RedisDistributedStore) GetLatencyEMA(providerID string) time.Duration {
	rdb := s.client.Raw()
	if rdb == nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	key := fmt.Sprintf("bettagate:latency:%s", providerID)
	vals, err := rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil || len(vals) == 0 {
		return 0
	}

	var total, count int64
	for _, v := range vals {
		if ms, parseErr := strconv.ParseInt(v, 10, 64); parseErr == nil {
			total += ms
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return time.Duration(total/count) * time.Millisecond
}
