package routing

import (
	"net/http"
	"testing"
	"time"
)

func TestCircuitBreaker_StateTransitions(t *testing.T) {
	cooldown := 50 * time.Millisecond
	cb := NewCircuitBreaker(3, cooldown)

	// Initial state should be Closed & Available
	if !cb.IsAvailable() {
		t.Errorf("expected new breaker to be available")
	}
	if cb.State() != CircuitClosed {
		t.Errorf("expected initial state Closed, got %v", cb.State())
	}

	// 2 failures: should stay Closed
	cb.RecordFailure(http.StatusBadGateway)
	cb.RecordFailure(http.StatusServiceUnavailable)
	if cb.State() != CircuitClosed {
		t.Errorf("expected state Closed after 2 failures, got %v", cb.State())
	}

	// 3rd failure: should trip to Open
	cb.RecordFailure(http.StatusInternalServerError)
	if cb.State() != CircuitOpen {
		t.Errorf("expected state Open after 3 failures, got %v", cb.State())
	}
	if cb.IsAvailable() {
		t.Errorf("expected Open breaker to be unavailable")
	}

	// Wait for cooldown to pass -> should enter HalfOpen
	time.Sleep(60 * time.Millisecond)
	if cb.State() != CircuitHalfOpen {
		t.Errorf("expected state HalfOpen after cooldown, got %v", cb.State())
	}
	if !cb.IsAvailable() {
		t.Errorf("expected HalfOpen breaker to be available")
	}

	// Record success -> should reset to Closed
	cb.RecordSuccess()
	if cb.State() != CircuitClosed {
		t.Errorf("expected state Closed after success, got %v", cb.State())
	}
}

func TestCircuitBreaker_Unauthorized_ImmediateOpen(t *testing.T) {
	cb := NewCircuitBreaker(3, 60*time.Second)

	// Single 401 Unauthorized should immediately trip circuit
	cb.RecordFailure(http.StatusUnauthorized)
	if cb.State() != CircuitOpen {
		t.Errorf("expected state Open immediately after 401, got %v", cb.State())
	}
}

func TestCircuitBreakerRegistry(t *testing.T) {
	reg := NewCircuitBreakerRegistry(3, 60*time.Second)

	cb1 := reg.Get("prov-1")
	cb2 := reg.Get("prov-1")
	if cb1 != cb2 {
		t.Errorf("registry returned different instances for same providerID")
	}

	cb3 := reg.Get("prov-2")
	if cb1 == cb3 {
		t.Errorf("registry returned same instance for different providerIDs")
	}
}

// fakeCircuitStore simulates the distributed Redis circuit state.
type fakeCircuitStore struct {
	open map[string]bool
}

func (f *fakeCircuitStore) IsCircuitOpen(providerID string) bool {
	return f.open[providerID]
}
func (f *fakeCircuitStore) RecordCircuitOpen(providerID string, _ time.Duration) {
	f.open[providerID] = true
}
func (f *fakeCircuitStore) ResetCircuit(providerID string) {
	delete(f.open, providerID)
}

func TestCircuitBreaker_SharedStateAcrossInstances(t *testing.T) {
	store := &fakeCircuitStore{open: map[string]bool{}}
	cooldown := 10 * time.Minute

	regA := NewCircuitBreakerRegistry(3, cooldown)
	regA.SetStateStore(store)
	cbA := regA.Get("prov-shared")

	regB := NewCircuitBreakerRegistry(3, cooldown)
	regB.SetStateStore(store)
	cbB := regB.Get("prov-shared")

	// Instance A trips the circuit; instance B must observe it as open.
	cbA.RecordFailure(http.StatusServiceUnavailable)
	cbA.RecordFailure(http.StatusServiceUnavailable)
	cbA.RecordFailure(http.StatusServiceUnavailable)

	if cbB.IsAvailable() {
		t.Errorf("expected instance B to see circuit open via shared store")
	}
	if cbB.State() != CircuitOpen {
		t.Errorf("expected instance B state Open, got %v", cbB.State())
	}
	if !store.open["prov-shared"] {
		t.Errorf("expected shared store to record open state")
	}

	// A successful probe on either instance resets the shared state.
	cbB.RecordSuccess()
	if store.open["prov-shared"] {
		t.Errorf("expected shared store to be reset after success")
	}
	if cbB.State() != CircuitClosed {
		t.Errorf("expected instance B state Closed after success, got %v", cbB.State())
	}

	// A new breaker on a third instance must honor the shared open state.
	store.open["prov-shared"] = true
	regC := NewCircuitBreakerRegistry(3, cooldown)
	regC.SetStateStore(store)
	if cbC := regC.Get("prov-shared"); cbC.IsAvailable() {
		t.Errorf("expected a fresh breaker to observe shared open state")
	}
}
