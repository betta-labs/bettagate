package routing

import (
	"math"
	"net/http"
	"testing"
	"time"
)

func TestPrioritySelector_CircuitBreakerFiltering(t *testing.T) {
	reg := NewCircuitBreakerRegistry(3, 60*time.Second)
	sel := &PrioritySelector{}

	targets := []RouteTarget{
		{ProviderID: "p1", ModelID: "m1", Priority: 1, Weight: 10},
		{ProviderID: "p2", ModelID: "m1", Priority: 2, Weight: 10},
	}

	// Normal: picks p1
	t1, err := sel.SelectTarget(targets, reg)
	if err != nil || t1.ProviderID != "p1" {
		t.Fatalf("expected p1, got %v (err: %v)", t1, err)
	}

	// Trip p1 circuit
	reg.Get("p1").RecordFailure(http.StatusUnauthorized)

	// Circuit open: should skip p1 and pick p2
	t2, err := sel.SelectTarget(targets, reg)
	if err != nil || t2.ProviderID != "p2" {
		t.Fatalf("expected p2 after p1 circuit open, got %v (err: %v)", t2, err)
	}
}

func TestSmoothWeightedSelector_Distribution(t *testing.T) {
	reg := NewCircuitBreakerRegistry(3, 60*time.Second)
	sel := NewSmoothWeightedSelector()

	targets := []RouteTarget{
		{ProviderID: "p1", ModelID: "m1", Weight: 70},
		{ProviderID: "p2", ModelID: "m1", Weight: 30},
	}

	counts := map[string]int{}
	total := 1000

	for i := 0; i < total; i++ {
		tTarget, err := sel.SelectTarget(targets, reg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		counts[tTarget.ProviderID]++
	}

	// p1 should be ~700 (70%), p2 should be ~300 (30%)
	p1Pct := float64(counts["p1"]) / float64(total)
	p2Pct := float64(counts["p2"]) / float64(total)

	if math.Abs(p1Pct-0.70) > 0.05 {
		t.Errorf("expected p1 ratio ~0.70, got %.2f (%d/%d)", p1Pct, counts["p1"], total)
	}
	if math.Abs(p2Pct-0.30) > 0.05 {
		t.Errorf("expected p2 ratio ~0.30, got %.2f (%d/%d)", p2Pct, counts["p2"], total)
	}
}

func TestSmoothWeightedSelector_BypassesOpenCircuit(t *testing.T) {
	reg := NewCircuitBreakerRegistry(3, 60*time.Second)
	sel := NewSmoothWeightedSelector()

	targets := []RouteTarget{
		{ProviderID: "p1", ModelID: "m1", Weight: 70},
		{ProviderID: "p2", ModelID: "m1", Weight: 30},
	}

	// Trip p1 circuit breaker
	reg.Get("p1").RecordFailure(http.StatusUnauthorized)

	// All selections must go to p2
	for i := 0; i < 10; i++ {
		tTarget, err := sel.SelectTarget(targets, reg)
		if err != nil || tTarget.ProviderID != "p2" {
			t.Fatalf("expected p2 when p1 is broken, got %v (err: %v)", tTarget, err)
		}
	}
}

func TestCanaryWeightedSelector_Distribution(t *testing.T) {
	reg := NewCircuitBreakerRegistry(3, 60*time.Second)
	sel := NewCanaryWeightedSelector()

	targets := []RouteTarget{
		{ProviderID: "p1", ModelID: "m1", Weight: 90},
		{ProviderID: "p2", ModelID: "m1", Weight: 10},
	}

	counts := map[string]int{}
	total := 10000

	for i := 0; i < total; i++ {
		tTarget, err := sel.SelectTarget(targets, reg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		counts[tTarget.ProviderID]++
	}

	// p1 (90% weight) should be ~90%, p2 (10% weight) should be ~10%
	p1Pct := float64(counts["p1"]) / float64(total)
	p2Pct := float64(counts["p2"]) / float64(total)

	if math.Abs(p1Pct-0.90) > 0.05 {
		t.Errorf("expected p1 ratio ~0.90, got %.2f (%d/%d)", p1Pct, counts["p1"], total)
	}
	if math.Abs(p2Pct-0.10) > 0.05 {
		t.Errorf("expected p2 ratio ~0.10, got %.2f (%d/%d)", p2Pct, counts["p2"], total)
	}
}
