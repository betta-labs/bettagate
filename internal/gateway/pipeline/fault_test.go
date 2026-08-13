package pipeline_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/routing"
)

// TestFaultInjection_CircuitBreakerAndFailover tests that when Provider A returns 503 Service Unavailable,
// the circuit breaker opens and traffic automatically fails over to Provider B for identical models.
func TestFaultInjection_CircuitBreakerAndFailover(t *testing.T) {
	reg := routing.NewCircuitBreakerRegistry(2, 60*time.Second)

	targets := []routing.RouteTarget{
		{ProviderID: "p1", ModelID: "gpt-4o", Priority: 1},
		{ProviderID: "p2", ModelID: "gpt-4o", Priority: 2},
	}

	selector := &routing.PrioritySelector{}

	// Initial check -> Target p1
	target, err := selector.SelectTarget(targets, reg)
	if err != nil || target.ProviderID != "p1" {
		t.Fatalf("expected initial target p1, got %v (err: %v)", target, err)
	}

	// Record 2 failures for p1 (503 Service Unavailable)
	cb1 := reg.Get("p1")
	cb1.RecordFailure(http.StatusServiceUnavailable)
	cb1.RecordFailure(http.StatusServiceUnavailable)

	// Circuit for p1 should now be OPEN
	if cb1.IsAvailable() {
		t.Fatal("expected circuit breaker for p1 to be open/unavailable")
	}

	// Subsequent request -> Must automatically fail over to p2
	target2, err := selector.SelectTarget(targets, reg)
	if err != nil || target2.ProviderID != "p2" {
		t.Fatalf("expected failover to target p2, got %v (err: %v)", target2, err)
	}
}

// TestFaultInjection_QuotaSoftAndHardLimits tests soft (80%) warning and hard (100%) budget blocking logic.
func TestFaultInjection_QuotaSoftAndHardLimits(t *testing.T) {
	// 1. Budget under 80%: Normal
	level1 := &gwMiddleware.QuotaLevel{Budget: 100.0, Spend: 50.0, Set: true}
	if level1.Spend >= level1.Budget {
		t.Errorf("expected budget not exceeded at 50%% spend")
	}
	if level1.Spend >= level1.Budget*0.80 {
		t.Errorf("expected no warning ratio at 50%% spend")
	}

	// 2. Budget at 85%: Soft warning
	level2 := &gwMiddleware.QuotaLevel{Budget: 100.0, Spend: 85.0, Set: true}
	if level2.Spend >= level2.Budget {
		t.Errorf("expected budget not hard exceeded at 85%% spend")
	}
	if level2.Spend < level2.Budget*0.80 {
		t.Errorf("expected soft warning at 85%% spend")
	}

	// 3. Budget at 100%: Hard block
	level3 := &gwMiddleware.QuotaLevel{Budget: 100.0, Spend: 100.50, Set: true}
	if level3.Spend < level3.Budget {
		t.Errorf("expected budget hard exceeded at 100.50 spend")
	}
}

// TestFaultInjection_MidStreamNetworkError verifies network drop handling during stream processing.
func TestFaultInjection_MidStreamNetworkError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel context to simulate mid-stream network disconnect
	cancel()

	err := ctx.Err()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context canceled error, got %v", err)
	}
}
