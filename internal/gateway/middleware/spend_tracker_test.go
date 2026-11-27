package middleware

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/betta-labs/bettagate/internal/redisclient"
)

func TestSpendTracker_L1CacheAndIncrement(t *testing.T) {
	tracker := NewSpendTracker(nil, 30*time.Second)

	var dbCalls atomic.Int32
	loader := func(_ context.Context) (float64, error) {
		dbCalls.Add(1)
		return 12.50, nil
	}

	// 1. Cold miss queries DB once
	got, err := tracker.GetSpend(context.Background(), "org", "org-1", loader)
	if err != nil {
		t.Fatalf("GetSpend failed: %v", err)
	}
	if got != 12.50 || dbCalls.Load() != 1 {
		t.Fatalf("expected (12.50, 1 db call), got (%v, %d)", got, dbCalls.Load())
	}

	// 2. Subsequent reads hit L1 cache without hitting DB
	got2, err := tracker.GetSpend(context.Background(), "org", "org-1", loader)
	if err != nil || got2 != 12.50 || dbCalls.Load() != 1 {
		t.Fatalf("expected L1 hit (12.50, 1 db call), got (%v, %d, %v)", got2, dbCalls.Load(), err)
	}

	// 3. AddSpend updates L1 counter immediately
	tracker.AddSpend(context.Background(), "org", "org-1", 3.25)
	got3, err := tracker.GetSpend(context.Background(), "org", "org-1", loader)
	if err != nil || got3 != 15.75 || dbCalls.Load() != 1 {
		t.Fatalf("expected updated L1 spend (15.75, 1 db call), got (%v, %d, %v)", got3, dbCalls.Load(), err)
	}
}

func TestSpendTracker_GracefulFallbackWhenRedisDown(t *testing.T) {
	// Point to an unreachable port; should fail fast and fall back to loader.
	badClient := redisclient.NewClient("127.0.0.1:1")
	if badClient != nil {
		defer badClient.Close()
	}
	tracker := NewSpendTracker(badClient, 30*time.Second)

	got, err := tracker.GetSpend(context.Background(), "key", "k-1", func(_ context.Context) (float64, error) {
		return 4.2, nil
	})
	if err != nil || got != 4.2 {
		t.Fatalf("expected fallback spend 4.2, got (%v, %v)", got, err)
	}
}
