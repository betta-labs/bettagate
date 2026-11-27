package routing

import (
	"math/rand"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type Selector interface {
	SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error)
}

type LatencyAwareSelector interface {
	Selector
	SetLatencyRegistry(registry *LatencyRegistry)
}

// PrioritySelector selects the highest priority available target (targets are pre-sorted by Priority ASC).
type PrioritySelector struct{}

func (s *PrioritySelector) SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error) {
	if len(targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	for i := range targets {
		if targets[i].Status == "disabled" {
			continue
		}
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
		if t.Status == "disabled" {
			continue
		}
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

// CanaryWeightedSelector selects targets proportionally to their relative weights
// (e.g., Target A Weight=90, Target B Weight=10 -> 90% / 10% canary traffic split),
// automatically bypassing circuit-broken targets.
type CanaryWeightedSelector struct {
	mu  sync.Mutex
	rnd *rand.Rand
}

func NewCanaryWeightedSelector() *CanaryWeightedSelector {
	return &CanaryWeightedSelector{
		rnd: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *CanaryWeightedSelector) SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error) {
	if len(targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var available []RouteTarget
	totalWeight := 0

	for _, t := range targets {
		if t.Status == "disabled" {
			continue
		}
		if breakers != nil && !breakers.Get(t.ProviderID).IsAvailable() {
			continue
		}
		w := t.Weight
		if w <= 0 {
			w = 1
		}
		totalWeight += w
		available = append(available, t)
	}

	if len(available) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	if len(available) == 1 {
		res := available[0]
		return &res, nil
	}

	r := s.rnd.Intn(totalWeight)
	accum := 0
	for _, t := range available {
		w := t.Weight
		if w <= 0 {
			w = 1
		}
		accum += w
		if r < accum {
			res := t
			return &res, nil
		}
	}

	res := available[0]
	return &res, nil
}

// LeastLatencySelector selects the target with the lowest estimated latency among available targets.
type LeastLatencySelector struct {
	latencies *LatencyRegistry
}

func (s *LeastLatencySelector) SetLatencyRegistry(registry *LatencyRegistry) {
	s.latencies = registry
}

func (s *LeastLatencySelector) SelectTarget(targets []RouteTarget, breakers *CircuitBreakerRegistry) (*RouteTarget, error) {
	if len(targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}

	var best *RouteTarget
	var minLatency time.Duration

	for i := range targets {
		if targets[i].Status == "disabled" {
			continue
		}
		if breakers != nil && !breakers.Get(targets[i].ProviderID).IsAvailable() {
			continue
		}

		latency := time.Duration(0)
		if s.latencies != nil {
			latency = s.latencies.GetLatency(targets[i].ProviderID)
		}

		if best == nil || latency < minLatency {
			best = &targets[i]
			minLatency = latency
		}
	}

	if best == nil {
		return nil, normalize.ErrNoHealthyUpstream
	}

	return best, nil
}
