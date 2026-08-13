package routing

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type CircuitState int32

const (
	CircuitClosed   CircuitState = 0
	CircuitOpen     CircuitState = 1
	CircuitHalfOpen CircuitState = 2
)

func (s CircuitState) String() string {
	switch s {
	case CircuitClosed:
		return "closed"
	case CircuitOpen:
		return "open"
	case CircuitHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

const (
	DefaultFailureThreshold = 3
	DefaultCooldownDuration = 60 * time.Second
)

// CircuitStateStore persists circuit state across gateway instances so a
// circuit opened by one replica is honored by all. Implementations must be
// safe for the hot path and fail closed to local state (return false) when the
// store is unavailable.
type CircuitStateStore interface {
	IsCircuitOpen(providerID string) bool
	RecordCircuitOpen(providerID string, cooldown time.Duration)
	ResetCircuit(providerID string)
}

// CircuitBreaker manages the availability state of a single provider or endpoint.
// Implements a 3-state state machine: Closed -> Open -> Half-Open -> Closed.
type CircuitBreaker struct {
	threshold        int32
	cooldown         time.Duration
	consecutiveFails atomic.Int32
	state            atomic.Int32
	openedAt         atomic.Int64 // Unix nanoseconds
	providerID       string
	store            CircuitStateStore
}

func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	if threshold <= 0 {
		threshold = DefaultFailureThreshold
	}
	if cooldown <= 0 {
		cooldown = DefaultCooldownDuration
	}
	return &CircuitBreaker{
		threshold: int32(threshold),
		cooldown:  cooldown,
	}
}

// State returns the current CircuitState.
func (cb *CircuitBreaker) State() CircuitState {
	// Honor a circuit opened by another gateway instance (shared state).
	if cb.store != nil && cb.store.IsCircuitOpen(cb.providerID) {
		if cb.state.Load() != int32(CircuitOpen) {
			// Treat the shared cooldown as already elapsed locally so that when
			// the store's key expires we transition to Half-Open immediately.
			cb.openedAt.Store(time.Now().Add(-cb.cooldown).UnixNano())
			cb.state.Store(int32(CircuitOpen))
		}
		return CircuitOpen
	}

	st := CircuitState(cb.state.Load())
	if st == CircuitOpen {
		// Check if cooldown has elapsed
		opened := cb.openedAt.Load()
		if opened > 0 && time.Since(time.Unix(0, opened)) >= cb.cooldown {
			// Transition to HalfOpen
			if cb.state.CompareAndSwap(int32(CircuitOpen), int32(CircuitHalfOpen)) {
				return CircuitHalfOpen
			}
		}
	}
	return st
}

// IsAvailable returns true if requests can be routed to this provider.
func (cb *CircuitBreaker) IsAvailable() bool {
	st := cb.State()
	return st == CircuitClosed || st == CircuitHalfOpen
}

// RecordSuccess registers a successful request, resetting the failure count and returning state to Closed.
func (cb *CircuitBreaker) RecordSuccess() {
	cb.consecutiveFails.Store(0)
	cb.state.Store(int32(CircuitClosed))
	if cb.store != nil {
		cb.store.ResetCircuit(cb.providerID)
	}
}

// RecordFailure registers an upstream failure.
// Client request parameter errors (400, 422) do not indicate provider outages and do not trip the breaker.
// If status code is 401 (invalid credentials) or consecutive failures >= threshold,
// the circuit breaker transitions to Open immediately.
func (cb *CircuitBreaker) RecordFailure(statusCode int) {
	if statusCode == http.StatusBadRequest || statusCode == http.StatusUnprocessableEntity {
		return
	}
	fails := cb.consecutiveFails.Add(1)

	if statusCode == http.StatusUnauthorized || fails >= cb.threshold {
		cb.openedAt.Store(time.Now().UnixNano())
		cb.state.Store(int32(CircuitOpen))
		if cb.store != nil {
			cb.store.RecordCircuitOpen(cb.providerID, cb.cooldown)
		}
	}
}

// CircuitBreakerRegistry manages per-provider CircuitBreaker instances in a thread-safe map.
type CircuitBreakerRegistry struct {
	mu        sync.RWMutex
	breakers  map[string]*CircuitBreaker
	threshold int
	cooldown  time.Duration
	store     CircuitStateStore
}

func NewCircuitBreakerRegistry(threshold int, cooldown time.Duration) *CircuitBreakerRegistry {
	return &CircuitBreakerRegistry{
		breakers:  make(map[string]*CircuitBreaker),
		threshold: threshold,
		cooldown:  cooldown,
	}
}

// SetStateStore attaches a distributed circuit state store (e.g. Redis) to the
// registry. It must be called before any breakers are created via Get.
func (r *CircuitBreakerRegistry) SetStateStore(store CircuitStateStore) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store = store
}

// Get returns the CircuitBreaker for a given providerID, creating one if it doesn't exist.
func (r *CircuitBreakerRegistry) Get(providerID string) *CircuitBreaker {
	if providerID == "" {
		return NewCircuitBreaker(r.threshold, r.cooldown)
	}

	r.mu.RLock()
	cb, ok := r.breakers[providerID]
	r.mu.RUnlock()
	if ok {
		return cb
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	cb, ok = r.breakers[providerID]
	if !ok {
		cb = NewCircuitBreaker(r.threshold, r.cooldown)
		cb.providerID = providerID
		cb.store = r.store
		r.breakers[providerID] = cb
	}
	return cb
}
