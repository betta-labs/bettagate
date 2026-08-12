package routing

import (
	"context"
	"testing"

	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

func TestMemoryResolverPriorityOrdering(t *testing.T) {
	resolver := NewMemoryResolver()

	rule := &domainRouting.Rule{
		OrgID:      "org-test-123",
		MatchModel: "gpt-4o",
		Strategy:   domainRouting.StrategyFailover,
	}

	targets := []RouteTarget{
		{ProviderID: "prov-backup", ModelID: "m2", UpstreamModel: "gpt-4o-2024-05-13", Priority: 2, Weight: 100},
		{ProviderID: "prov-primary", ModelID: "m1", UpstreamModel: "gpt-4o-2024-08-06", Priority: 1, Weight: 50},
		{ProviderID: "prov-secondary", ModelID: "m3", UpstreamModel: "gpt-4o-2024-08-06", Priority: 1, Weight: 100},
	}

	resolver.RegisterRule(rule, targets)

	route, err := resolver.Resolve(context.Background(), "org-test-123", "gpt-4o")
	if err != nil {
		t.Fatalf("failed to resolve route: %v", err)
	}

	if len(route.Targets) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(route.Targets))
	}

	// Target at Priority 1 with Weight 100 should be first
	if route.Targets[0].ProviderID != "prov-secondary" {
		t.Errorf("expected first target prov-secondary (Priority 1, Weight 100), got %s", route.Targets[0].ProviderID)
	}

	// Target at Priority 1 with Weight 50 should be second
	if route.Targets[1].ProviderID != "prov-primary" {
		t.Errorf("expected second target prov-primary (Priority 1, Weight 50), got %s", route.Targets[1].ProviderID)
	}

	// Target at Priority 2 should be third
	if route.Targets[2].ProviderID != "prov-backup" {
		t.Errorf("expected third target prov-backup (Priority 2), got %s", route.Targets[2].ProviderID)
	}

	primary, err := route.PrimaryTarget()
	if err != nil {
		t.Fatalf("failed to get primary target: %v", err)
	}
	if primary.ProviderID != "prov-secondary" {
		t.Errorf("expected primary provider prov-secondary, got %s", primary.ProviderID)
	}
}

func TestMemoryResolverNotFound(t *testing.T) {
	resolver := NewMemoryResolver()

	_, err := resolver.Resolve(context.Background(), "org-unknown", "gpt-4o")
	if err != normalize.ErrModelNotFound {
		t.Errorf("expected ErrModelNotFound for unknown org, got %v", err)
	}
}
