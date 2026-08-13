package cache_test

import (
	"context"
	"bytes"
	"testing"
	"time"

	"github.com/betta-labs/bettagate/internal/cache"
)

func TestCosineSimilarity_ExactAndOrthogonal(t *testing.T) {
	v1 := []float32{1.0, 0.0, 0.0}
	v2 := []float32{1.0, 0.0, 0.0}
	v3 := []float32{0.0, 1.0, 0.0}

	simIdentical := cache.CosineSimilarity(v1, v2)
	if simIdentical < 0.9999 {
		t.Errorf("expected CosineSimilarity of identical vectors ~1.0, got %f", simIdentical)
	}

	simOrthogonal := cache.CosineSimilarity(v1, v3)
	if simOrthogonal > 0.0001 {
		t.Errorf("expected CosineSimilarity of orthogonal vectors ~0.0, got %f", simOrthogonal)
	}
}

func TestSemanticCache_EndToEndInProcessVectorSearch(t *testing.T) {
	ctx := context.Background()

	// Mock embedder: converts string length into a 3D normalized vector
	mockEmbedder := cache.EmbedderFunc(func(ctx context.Context, text string) ([]float32, error) {
		if text == "What is the capital of France?" {
			return []float32{0.8, 0.6, 0.0}, nil
		}
		if text == "Can you tell me the capital city of France?" {
			// Highly similar prompt (> 0.95 similarity)
			return []float32{0.82, 0.57, 0.0}, nil
		}
		// Unrelated prompt
		return []float32{0.0, 0.0, 1.0}, nil
	})

	store := cache.NewMemoryStore(100)
	semCache := cache.NewSemanticCache(mockEmbedder, store, 0.90, 1*time.Hour)

	model := "gpt-4o"
	payload := []byte(`{"id":"chatcmpl-123","choices":[{"message":{"content":"Paris"}}]}`)

	// 1. Put prompt A into cache
	q1 := semCache.Begin(ctx, "What is the capital of France?")
	if err := q1.Put(model, payload); err != nil {
		t.Fatalf("failed to put semantic cache payload: %v", err)
	}

	// 2. Query with prompt B (semantically similar) -> Should HIT
	q2 := semCache.Begin(ctx, "Can you tell me the capital city of France?")
	hitData, hit, err := q2.Get(model)
	if err != nil {
		t.Fatalf("unexpected error during semantic cache get: %v", err)
	}
	if !hit {
		t.Fatal("expected semantic cache HIT for similar vector prompt")
	}
	if !bytes.Equal(hitData, payload) {
		t.Errorf("got payload %s, want %s", string(hitData), string(payload))
	}

	// 3. Query with prompt C (unrelated vector) -> Should MISS
	q3 := semCache.Begin(ctx, "How do I bake a chocolate cake?")
	_, hitUnrelated, _ := q3.Get(model)
	if hitUnrelated {
		t.Fatal("expected semantic cache MISS for unrelated vector prompt")
	}
}
