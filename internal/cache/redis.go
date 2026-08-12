package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/betta-labs/bettagate/internal/redisclient"
)

// RedisStore persists semantic cache buckets in Redis as JSON blobs keyed by
// model, enabling cache sharing across gateway replicas. Lookups scan the
// bucket client-side (acceptable for v0.1 scale).
type RedisStore struct {
	client *redisclient.Client
}

func NewRedisStore(addr string) *RedisStore {
	return &RedisStore{client: redisclient.NewClient(addr)}
}

func (r *RedisStore) key(model string) string {
	return "bettagate:semcache:" + model
}

func (r *RedisStore) Get(_ context.Context, model string, vec []float32, threshold float64) ([]byte, bool, error) {
	if r.client == nil {
		return nil, false, nil
	}
	res, err := r.client.Do("GET", r.key(model))
	if err != nil {
		return nil, false, nil // graceful miss
	}
	raw, ok := redisclient.ParseBulkString(res)
	if !ok || raw == "" {
		return nil, false, nil
	}
	var bucket []*Entry
	if err := json.Unmarshal([]byte(raw), &bucket); err != nil {
		return nil, false, nil
	}

	now := time.Now()
	best := float64(0)
	var bestPayload []byte
	for _, e := range bucket {
		if e == nil || !e.ExpiresAt.After(now) {
			continue
		}
		if sim := CosineSimilarity(vec, e.Vector); sim > best {
			best = sim
			bestPayload = e.Payload
		}
	}
	if best >= threshold {
		return bestPayload, true, nil
	}
	return nil, false, nil
}

func (r *RedisStore) Put(ctx context.Context, model string, vec []float32, payload []byte, ttl time.Duration) error {
	if r.client == nil {
		return fmt.Errorf("cache: redis store not configured")
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	key := r.key(model)

	var bucket []*Entry
	if res, err := r.client.Do("GET", key); err == nil {
		if raw, ok := redisclient.ParseBulkString(res); ok && raw != "" {
			_ = json.Unmarshal([]byte(raw), &bucket)
		}
	}
	now := time.Now()
	live := bucket[:0]
	for _, e := range bucket {
		if e != nil && e.ExpiresAt.After(now) {
			live = append(live, e)
		}
	}
	live = append(live, &Entry{
		Vector:    vec,
		Payload:   payload,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	})

	raw, err := json.Marshal(live)
	if err != nil {
		return err
	}
	_, err = r.client.Do("SET", key, string(raw), "EX", strconv.Itoa(int(ttl.Seconds())))
	return err
}

var _ Store = (*MemoryStore)(nil)
var _ Store = (*RedisStore)(nil)
