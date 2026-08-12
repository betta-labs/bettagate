package cache

import (
	"context"
	"sync"
	"time"
)

// MemoryStore is an in-process semantic cache: per-model vector buckets scanned
// linearly with cosine similarity. Suitable for single-instance deployments
// and as the fallback when Redis is unavailable.
type MemoryStore struct {
	mu         sync.Mutex
	maxEntries int
	entries    map[string][]*Entry
}

func NewMemoryStore(maxEntries int) *MemoryStore {
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}
	return &MemoryStore{
		maxEntries: maxEntries,
		entries:    make(map[string][]*Entry),
	}
}

func (m *MemoryStore) Get(_ context.Context, model string, vec []float32, threshold float64) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.prune(model)
	best := float64(0)
	var bestPayload []byte
	for _, e := range bucket {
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

func (m *MemoryStore) Put(_ context.Context, model string, vec []float32, payload []byte, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	bucket := m.prune(model)
	bucket = append(bucket, &Entry{
		Vector:    vec,
		Payload:   payload,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	})
	if len(bucket) > m.maxEntries {
		// Evict oldest entry to keep the bucket bounded.
		oldest := 0
		for i := 1; i < len(bucket); i++ {
			if bucket[i].CreatedAt.Before(bucket[oldest].CreatedAt) {
				oldest = i
			}
		}
		bucket = append(bucket[:oldest], bucket[oldest+1:]...)
	}
	m.entries[model] = bucket
	return nil
}

// prune drops expired entries from a bucket and returns the live slice.
func (m *MemoryStore) prune(model string) []*Entry {
	bucket := m.entries[model]
	if len(bucket) == 0 {
		return bucket
	}
	now := time.Now()
	live := bucket[:0]
	for _, e := range bucket {
		if e.ExpiresAt.After(now) {
			live = append(live, e)
		}
	}
	return live
}
