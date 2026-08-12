package cache

import (
	"context"
	"math"
	"sync/atomic"
	"testing"
	"time"
)

func TestCosineSimilarity(t *testing.T) {
	// Identical vectors -> 1.0
	if sim := CosineSimilarity([]float32{1, 2, 3}, []float32{1, 2, 3}); math.Abs(sim-1) > 1e-6 {
		t.Errorf("identical vectors: expected 1, got %v", sim)
	}
	// Orthogonal vectors -> 0
	if sim := CosineSimilarity([]float32{1, 0}, []float32{0, 1}); math.Abs(sim) > 1e-6 {
		t.Errorf("orthogonal vectors: expected 0, got %v", sim)
	}
	// Length mismatch -> 0
	if sim := CosineSimilarity([]float32{1}, []float32{1, 2}); sim != 0 {
		t.Errorf("length mismatch: expected 0, got %v", sim)
	}
}

func TestMemoryStore_GetPutThreshold(t *testing.T) {
	store := NewMemoryStore(10)
	ctx := context.Background()

	if err := store.Put(ctx, "m1", []float32{1, 0, 0}, []byte("resp-a"), time.Minute); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// Exact vector -> hit
	payload, hit, err := store.Get(ctx, "m1", []float32{1, 0, 0}, 0.95)
	if err != nil || !hit || string(payload) != "resp-a" {
		t.Errorf("expected hit with resp-a, got hit=%v payload=%q err=%v", hit, payload, err)
	}

	// Nearly identical vector -> hit above threshold
	payload, hit, err = store.Get(ctx, "m1", []float32{0.999, 0.001, 0}, 0.95)
	if err != nil || !hit {
		t.Errorf("expected hit for near-identical vector, got hit=%v err=%v", hit, err)
	}

	// Dissimilar vector -> miss
	if _, hit, err := store.Get(ctx, "m1", []float32{0, 1, 0}, 0.95); err != nil || hit {
		t.Errorf("expected miss for orthogonal vector, got hit=%v err=%v", hit, err)
	}

	// Expired entry -> miss
	if err := store.Put(ctx, "m2", []float32{1}, []byte("expired"), 30*time.Millisecond); err != nil {
		t.Fatalf("Put expired failed: %v", err)
	}
	time.Sleep(40 * time.Millisecond)
	if _, hit, _ := store.Get(ctx, "m2", []float32{1}, 0.95); hit {
		t.Error("expected miss for expired entry")
	}
}

type countingEmbedder struct {
	calls atomic.Int32
	vecs  map[string][]float32
}

func (c *countingEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	c.calls.Add(1)
	return c.vecs[text], nil
}

func TestSemanticCache_QueryEmbedsOnceAndHits(t *testing.T) {
	embedder := &countingEmbedder{vecs: map[string][]float32{
		"hello": {1, 0, 0},
	}}
	store := NewMemoryStore(10)
	c := NewSemanticCache(embedder, store, 0.95, time.Minute)
	ctx := context.Background()

	q := c.Begin(ctx, "hello")
	if _, hit, err := q.Get("m1"); err != nil || hit {
		t.Fatalf("expected initial miss, got hit=%v err=%v", hit, err)
	}
	if err := q.Put("m1", []byte("payload")); err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if embedder.calls.Load() != 1 {
		t.Errorf("expected single embedding call for miss+store, got %d", embedder.calls.Load())
	}

	q2 := c.Begin(ctx, "hello")
	payload, hit, err := q2.Get("m1")
	if err != nil || !hit || string(payload) != "payload" {
		t.Errorf("expected hit with payload, got hit=%v payload=%q err=%v", hit, payload, err)
	}
	if embedder.calls.Load() != 2 {
		t.Errorf("expected second embedding call for new query, got %d", embedder.calls.Load())
	}
}
