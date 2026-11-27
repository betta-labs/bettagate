package routing

import (
	"sync"
	"time"
)

// LatencyStore persists latency metrics across gateway instances.
type LatencyStore interface {
	RecordLatency(providerID string, latency time.Duration)
	GetLatencyEMA(providerID string) time.Duration
}

// LatencyRegistry manages per-provider latency metrics.
type LatencyRegistry struct {
	mu        sync.RWMutex
	latencies map[string]time.Duration
	store     LatencyStore
}

func NewLatencyRegistry(store LatencyStore) *LatencyRegistry {
	return &LatencyRegistry{
		latencies: make(map[string]time.Duration),
		store:     store,
	}
}

// RecordLatency records a new latency sample for a provider.
func (r *LatencyRegistry) RecordLatency(providerID string, latency time.Duration) {
	if r.store != nil {
		r.store.RecordLatency(providerID, latency)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	// Local cache update (simple EMA or last value for now)
	r.latencies[providerID] = latency
}

// GetLatency returns the estimated latency for a provider.
func (r *LatencyRegistry) GetLatency(providerID string) time.Duration {
	if r.store != nil {
		if l := r.store.GetLatencyEMA(providerID); l > 0 {
			return l
		}
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.latencies[providerID]
}
