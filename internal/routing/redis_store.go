package routing

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/redisclient"
)

// RedisDistributedStore manages distributed rate limits & circuit state in Redis.
type RedisDistributedStore struct {
	client   *redisclient.Client
	rpmLimit int
}

var _ CircuitStateStore = (*RedisDistributedStore)(nil)
var _ HealthStateStore = (*RedisDistributedStore)(nil)

func NewRedisDistributedStore(redisAddr string, rpmLimit int) *RedisDistributedStore {
	return &RedisDistributedStore{
		client:   redisclient.NewClient(redisAddr),
		rpmLimit: rpmLimit,
	}
}

func (s *RedisDistributedStore) Limit() int {
	return s.rpmLimit
}

func (s *RedisDistributedStore) Allow(key string) (bool, int, time.Duration) {
	if s.client == nil {
		return true, s.rpmLimit, 60 * time.Second
	}

	now := time.Now()
	minuteKey := fmt.Sprintf("bettagate:ratelimit:rpm:%s:%d", key, now.Unix()/60)

	res, err := s.client.Do("INCR", minuteKey)
	if err != nil {
		// Graceful fallback on Redis failure: allow request
		return true, s.rpmLimit, 60 * time.Second
	}

	// Set TTL on key creation
	lines := strings.Split(res, "\r\n")
	valStr := ""
	for _, l := range lines {
		if strings.HasPrefix(l, ":") {
			valStr = strings.TrimPrefix(l, ":")
			break
		}
	}

	count, _ := strconv.Atoi(valStr)
	if count == 1 {
		_, _ = s.client.Do("EXPIRE", minuteKey, "120")
	}

	remaining := s.rpmLimit - count
	if remaining < 0 {
		remaining = 0
	}

	resetIn := time.Duration(60-now.Second()) * time.Second
	if resetIn <= 0 {
		resetIn = time.Second
	}

	allowed := count <= s.rpmLimit
	return allowed, remaining, resetIn
}

// SetCircuitCooldown records an upstream provider cooldown in Redis.
func (s *RedisDistributedStore) SetCircuitCooldown(providerID string, durationSeconds int) error {
	if s.client == nil {
		return nil
	}
	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	_, err := s.client.Do("SET", key, "open", "EX", strconv.Itoa(durationSeconds))
	return err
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
	if s.client == nil {
		return
	}
	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	_, _ = s.client.Do("DEL", key)
}

// IsCircuitInCooldown checks if provider is currently circuit-broken in Redis.
func (s *RedisDistributedStore) IsCircuitInCooldown(providerID string) bool {
	if s.client == nil {
		return false
	}
	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	res, err := s.client.Do("EXISTS", key)
	if err != nil {
		return false
	}
	return strings.Contains(res, ":1")
}

// SetProviderHealth implements HealthStateStore: healthy clears the shared
// down-marker; unhealthy persists it with a TTL.
func (s *RedisDistributedStore) SetProviderHealth(providerID string, healthy bool, ttl time.Duration) {
	if s.client == nil {
		return
	}
	key := fmt.Sprintf("bettagate:health:%s", providerID)
	if healthy {
		_, _ = s.client.Do("DEL", key)
		return
	}
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	_, _ = s.client.Do("SET", key, "down", "EX", strconv.Itoa(int(ttl.Seconds())))
}

// IsProviderHealthDown implements HealthStateStore.
func (s *RedisDistributedStore) IsProviderHealthDown(providerID string) bool {
	if s.client == nil {
		return false
	}
	key := fmt.Sprintf("bettagate:health:%s", providerID)
	res, err := s.client.Do("EXISTS", key)
	if err != nil {
		return false
	}
	return strings.Contains(res, ":1")
}
