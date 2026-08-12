package routing

import (
	"sync"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type Selector interface {
	SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error)
}

// PrioritySelector selects the highest priority available target (targets are pre-sorted by Priority ASC).
type PrioritySelector struct{}

func (s *PrioritySelector) SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error) {
	if len(targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	for i := range targets {
		if breakers == nil || breakers.Get(targets[i].ProviderID).IsAvailable() {
			return &targets[i], nil
		}
	}
	return nil, normalize.ErrNoHealthyUpstream
}

// targetWeightState holds dynamic current/effective weights for Smooth WRR.
type targetWeightState struct {
	target          RouteTarget
	currentWeight   int
	effectiveWeight int
}

// SmoothWeightedSelector implements Nginx's Smooth Weighted Round-Robin selection algorithm.
// Ensures uniform distribution without bursts across weighted targets, automatically bypassing circuit-broken targets.
type SmoothWeightedSelector struct {
	mu     sync.Mutex
	states map[string]*targetWeightState // key: providerID:modelID
}

func NewSmoothWeightedSelector() *SmoothWeightedSelector {
	return &SmoothWeightedSelector{
		states: make(map[string]*targetWeightState),
	}
}

func (s *SmoothWeightedSelector) SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error) {
	if len(targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Filter targets that pass circuit breaker checks
	var available []*targetWeightState
	totalWeight := 0

	for _, t := range targets {
		if breakers != nil && !breakers.Get(t.ProviderID).IsAvailable() {
			continue
		}

		key := t.ProviderID + ":" + t.ModelID
		st, ok := s.states[key]
		if !ok {
			weight := t.Weight
			if weight <= 0 {
				weight = 1
			}
			st = &targetWeightState{
				target:          t,
				currentWeight:   0,
				effectiveWeight: weight,
			}
			s.states[key] = st
		}
		// Ensure effectiveWeight matches target weight if updated
		if t.Weight > 0 && st.effectiveWeight != t.Weight {
			st.effectiveWeight = t.Weight
		}

		st.currentWeight += st.effectiveWeight
		totalWeight += st.effectiveWeight
		available = append(available, st)
	}

	if len(available) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	// Pick target with maximum currentWeight
	var best *targetWeightState
	for _, st := range available {
		if best == nil || st.currentWeight > best.currentWeight {
			best = st
		}
	}

	best.currentWeight -= totalWeight
	res := best.target
	return &res, nil
}
