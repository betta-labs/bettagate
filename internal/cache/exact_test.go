package cache

import (
	"testing"
	"time"
)

func TestExactCache_GetPutExpiryEviction(t *testing.T) {
	c := NewExactCache(2)

	c.Put("a", []byte("1"), time.Minute)
	c.Put("b", []byte("2"), time.Minute)
	if p, ok := c.Get("a"); !ok || string(p) != "1" {
		t.Errorf("expected a=1, got %q %v", p, ok)
	}

	// Adding a third entry evicts the oldest ("a").
	c.Put("c", []byte("3"), time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Error("expected oldest entry to be evicted")
	}
	if _, ok := c.Get("b"); !ok {
		t.Error("expected b to survive eviction")
	}

	// Expired entries are treated as misses.
	c.Put("exp", []byte("x"), 10*time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	if _, ok := c.Get("exp"); ok {
		t.Error("expected expired entry to miss")
	}
}
