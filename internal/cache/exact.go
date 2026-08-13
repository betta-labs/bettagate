package cache

import (
	"sync"
	"time"
)

// ExactCache is a deterministic (exact-match) response cache keyed by a request
// fingerprint. Lookups cost nothing (no embedding), making it the first layer
// checked before the semantic cache.
type ExactCache struct {
	mu      sync.Mutex
	max     int
	entries map[string]exactEntry
}

type exactEntry struct {
	Payload   []byte
	ExpiresAt time.Time
	CreatedAt time.Time
}

func NewExactCache(max int) *ExactCache {
	if max <= 0 {
		max = DefaultMaxEntries
	}
	return &ExactCache{
		max:     max,
		entries: make(map[string]exactEntry),
	}
}

func (c *ExactCache) Get(key string) ([]byte, bool) {
	if key == "" {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.ExpiresAt) {
		delete(c.entries, key)
		return nil, false
	}
	return e.Payload, true
}

func (c *ExactCache) Put(key string, payload []byte, ttl time.Duration) {
	if key == "" || len(payload) == 0 {
		return
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.entries[key] = exactEntry{Payload: payload, ExpiresAt: now.Add(ttl), CreatedAt: now}
	if len(c.entries) > c.max {
		// Evict the oldest entry to bound memory.
		var oldestKey string
		var oldest time.Time
		for k, e := range c.entries {
			if oldestKey == "" || e.CreatedAt.Before(oldest) {
				oldestKey = k
				oldest = e.CreatedAt
			}
		}
		delete(c.entries, oldestKey)
	}
}
