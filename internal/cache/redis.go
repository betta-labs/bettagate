package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/betta-labs/bettagate/internal/redisclient"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RedisStore persists semantic cache entries across gateway replicas using
// individual TTL-backed entry keys and a bounded per-model ZSET index.
// This avoids single-key JSON blob read-modify-write races and supports
// arbitrary payload sizes via go-redis/v9.
type RedisStore struct {
	client     *redisclient.Client
	maxEntries int
}

func NewRedisStore(addr string) *RedisStore {
	return NewRedisStoreWithClient(redisclient.NewClient(addr), DefaultMaxEntries)
}

func NewRedisStoreWithClient(client *redisclient.Client, maxEntries int) *RedisStore {
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}
	return &RedisStore{
		client:     client,
		maxEntries: maxEntries,
	}
}

func (r *RedisStore) indexKey(model string) string {
	return "bettagate:semcache:idx:" + model
}

func (r *RedisStore) entryKey(model, id string) string {
	return "bettagate:semcache:entry:" + model + ":" + id
}

func (r *RedisStore) Get(ctx context.Context, model string, vec []float32, threshold float64) ([]byte, bool, error) {
	rdb := r.client.Raw()
	if rdb == nil {
		return nil, false, nil
	}

	opCtx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()

	ids, err := rdb.ZRevRange(opCtx, r.indexKey(model), 0, int64(r.maxEntries-1)).Result()
	if err != nil || len(ids) == 0 {
		return nil, false, nil // graceful miss
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = r.entryKey(model, id)
	}

	vals, err := rdb.MGet(opCtx, keys...).Result()
	if err != nil {
		return nil, false, nil
	}

	now := time.Now()
	best := float64(0)
	var bestPayload []byte
	var expiredIDs []any

	for i, raw := range vals {
		if raw == nil {
			expiredIDs = append(expiredIDs, ids[i])
			continue
		}
		str, ok := raw.(string)
		if !ok || str == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(str), &e); err != nil || !e.ExpiresAt.After(now) {
			expiredIDs = append(expiredIDs, ids[i])
			continue
		}
		if sim := CosineSimilarity(vec, e.Vector); sim > best {
			best = sim
			bestPayload = e.Payload
		}
	}

	// Best-effort cleanup of expired index members so index stays clean.
	if len(expiredIDs) > 0 {
		_ = rdb.ZRem(opCtx, r.indexKey(model), expiredIDs...).Err()
	}

	if best >= threshold && len(bestPayload) > 0 {
		return bestPayload, true, nil
	}
	return nil, false, nil
}

func (r *RedisStore) Put(ctx context.Context, model string, vec []float32, payload []byte, ttl time.Duration) error {
	rdb := r.client.Raw()
	if rdb == nil {
		return fmt.Errorf("cache: redis store not configured")
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}

	now := time.Now()
	entry := Entry{
		Vector:    vec,
		Payload:   payload,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	entryID := uuid.NewString()
	idxKey := r.indexKey(model)
	entKey := r.entryKey(model, entryID)

	opCtx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()

	pipe := rdb.Pipeline()
	pipe.Set(opCtx, entKey, raw, ttl)
	pipe.ZAdd(opCtx, idxKey, redis.Z{Score: float64(now.UnixNano()), Member: entryID})
	pipe.ZRemRangeByRank(opCtx, idxKey, 0, -int64(r.maxEntries)-1)
	pipe.Expire(opCtx, idxKey, ttl+time.Minute)
	_, err = pipe.Exec(opCtx)
	return err
}

var _ Store = (*MemoryStore)(nil)
var _ Store = (*RedisStore)(nil)
