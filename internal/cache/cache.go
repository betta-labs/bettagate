// Package cache implements the gateway's semantic response cache: requests are
// embedded, compared by cosine similarity, and identical/similar deterministic
// calls short-circuit before hitting an upstream provider.
package cache

import (
	"context"
	"math"
	"time"
)

const (
	DefaultThreshold  = 0.95
	DefaultTTL        = 24 * time.Hour
	DefaultMaxEntries = 4096
)

// Embedder converts a prompt into a dense vector for similarity search.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// EmbedderFunc adapts a function to the Embedder interface.
type EmbedderFunc func(ctx context.Context, text string) ([]float32, error)

func (f EmbedderFunc) Embed(ctx context.Context, text string) ([]float32, error) {
	return f(ctx, text)
}

// Entry is one cached response for a model bucket.
type Entry struct {
	Vector    []float32 `json:"vector"`
	Payload   []byte    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Store persists per-model vector buckets. Implementations must be safe for
// concurrent use and degrade gracefully (miss, no error) when unavailable.
type Store interface {
	Get(ctx context.Context, model string, vec []float32, threshold float64) ([]byte, bool, error)
	Put(ctx context.Context, model string, vec []float32, payload []byte, ttl time.Duration) error
}

// SemanticCache ties an Embedder and a Store together. A Query embeds the
// request text exactly once, then uses it for both lookup and store.
type SemanticCache struct {
	embedder  Embedder
	store     Store
	threshold float64
	ttl       time.Duration
}

func NewSemanticCache(embedder Embedder, store Store, threshold float64, ttl time.Duration) *SemanticCache {
	if embedder == nil || store == nil {
		return nil
	}
	if threshold <= 0 || threshold > 1 {
		threshold = DefaultThreshold
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &SemanticCache{embedder: embedder, store: store, threshold: threshold, ttl: ttl}
}

func (c *SemanticCache) Threshold() float64 { return c.threshold }

// Begin creates a query for the given request text. The vector is embedded
// lazily on first use so a cache miss still only pays one embedding call.
func (c *SemanticCache) Begin(ctx context.Context, text string) *Query {
	return &Query{cache: c, ctx: ctx, text: text}
}

type Query struct {
	cache    *SemanticCache
	ctx      context.Context
	text     string
	vec      []float32
	embedErr error
}

func (q *Query) vector() ([]float32, error) {
	if q.embedErr != nil {
		return nil, q.embedErr
	}
	if q.vec == nil {
		q.vec, q.embedErr = q.cache.embedder.Embed(q.ctx, q.text)
	}
	return q.vec, q.embedErr
}

// Get returns a cached payload when a stored vector is similar enough.
func (q *Query) Get(model string) ([]byte, bool, error) {
	vec, err := q.vector()
	if err != nil {
		return nil, false, err
	}
	return q.cache.store.Get(q.ctx, model, vec, q.cache.threshold)
}

// Put stores the response payload for the query text under the model bucket.
func (q *Query) Put(model string, payload []byte) error {
	vec, err := q.vector()
	if err != nil {
		return err
	}
	return q.cache.store.Put(q.ctx, model, vec, payload, q.cache.ttl)
}

// CosineSimilarity returns the cosine similarity between two vectors.
func CosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
