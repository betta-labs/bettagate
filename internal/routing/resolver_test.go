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

func TestMemoryResolverListMatchModels(t *testing.T) {
	resolver := NewMemoryResolver()

	// Global (wildcard org) rules
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "*", MatchModel: "gpt-4o", Targets: []RouteTarget{{ProviderID: "p1", ModelID: "m1"}}})
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "*", MatchModel: "claude-3-5-sonnet", Targets: []RouteTarget{{ProviderID: "p2", ModelID: "m2"}}})
	// Org-specific rule (should also appear) + a duplicate alias in global scope (deduped)
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "org-1", MatchModel: "deepseek-r1", Targets: []RouteTarget{{ProviderID: "p3", ModelID: "m3"}}})
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "org-1", MatchModel: "gpt-4o", Targets: []RouteTarget{{ProviderID: "p4", ModelID: "m4"}}})

	// Unknown org -> only global rules
	got := resolver.ListMatchModels("org-unknown")
	if len(got) != 2 {
		t.Fatalf("expected 2 global aliases for unknown org, got %d", len(got))
	}

	// org-1 -> global + org-specific (deduped)
	got = resolver.ListMatchModels("org-1")
	if len(got) != 3 {
		t.Fatalf("expected 3 aliases for org-1 (gpt-4o, claude-3-5-sonnet, deepseek-r1), got %d", len(got))
	}
	// Sorted alphabetically
	wantOrder := []string{"claude-3-5-sonnet", "deepseek-r1", "gpt-4o"}
	for i, m := range got {
		if m.ID != wantOrder[i] {
			t.Errorf("alias[%d]: expected %s, got %s", i, wantOrder[i], m.ID)
		}
		if m.Object != "model" {
			t.Errorf("alias %s: expected object=model, got %s", m.ID, m.Object)
		}
	}

	// Empty resolver returns empty (not nil)
	empty := NewMemoryResolver().ListMatchModels("org-x")
	if len(empty) != 0 {
		t.Errorf("expected empty list for empty resolver, got %d", len(empty))
	}
}

func TestMemoryResolverUnregisterRule(t *testing.T) {
	resolver := NewMemoryResolver()
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "org-1", MatchModel: "gpt-4o", Targets: []RouteTarget{{ProviderID: "p1", ModelID: "m1"}}})
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "org-1", MatchModel: "deepseek-r1", Targets: []RouteTarget{{ProviderID: "p2", ModelID: "m2"}}})
	resolver.RegisterResolvedRoute(&ResolvedRoute{OrgID: "*", MatchModel: "gpt-4o", Targets: []RouteTarget{{ProviderID: "p3", ModelID: "m3"}}})

	// Removing an org-specific alias must make that alias unresolvable for the
	// org (no fallback exists) while leaving other aliases untouched.
	resolver.UnregisterRule("org-1", "deepseek-r1")
	if _, err := resolver.Resolve(context.Background(), "org-1", "deepseek-r1"); err != normalize.ErrModelNotFound {
		t.Errorf("expected ErrModelNotFound after unregister, got %v", err)
	}
	// gpt-4o still resolves for org-1 via the global wildcard rule.
	if _, err := resolver.Resolve(context.Background(), "org-unknown", "gpt-4o"); err != nil {
		t.Errorf("global alias should still resolve, got %v", err)
	}
	if _, err := resolver.Resolve(context.Background(), "org-1", "gpt-4o"); err != nil {
		t.Errorf("org-1 gpt-4o should fall back to global rule, got %v", err)
	}
}

func TestMemoryResolver_ConditionalRouting(t *testing.T) {
	resolver := NewMemoryResolver()
	resolver.RegisterResolvedRoute(&ResolvedRoute{
		OrgID:      "org-1",
		MatchModel: "gpt-4o",
		Strategy:   "canary",
		Targets: []RouteTarget{
			{ProviderID: "stable", ModelID: "gpt-4o", Weight: 90},
			{ProviderID: "gold-canary", ModelID: "gpt-4o", Weight: 10, Conditions: map[string]string{"tier": "gold"}},
			{ProviderID: "silver-canary", ModelID: "gpt-4o", Weight: 10, Conditions: map[string]string{"tier": "silver"}},
		},
	})

	ids := func(route *ResolvedRoute, err error) ([]string, error) {
		if err != nil {
			return nil, err
		}
		out := make([]string, 0, len(route.Targets))
		for _, t := range route.Targets {
			out = append(out, t.ProviderID)
		}
		return out, nil
	}

	// No attributes: only the unconditional stable target is eligible.
	got, err := ids(resolver.ResolveWithMetadata(context.Background(), "org-1", "gpt-4o", nil))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if len(got) != 1 || got[0] != "stable" {
		t.Errorf("expected only stable target, got %v", got)
	}

	// tier=gold: stable + gold canary.
	got, err = ids(resolver.ResolveWithMetadata(context.Background(), "org-1", "gpt-4o", map[string]string{"tier": "gold"}))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if len(got) != 2 || got[1] != "gold-canary" {
		t.Errorf("expected stable+gold-canary, got %v", got)
	}

	// tier=platinum: no canary matches -> only stable.
	got, err = ids(resolver.ResolveWithMetadata(context.Background(), "org-1", "gpt-4o", map[string]string{"tier": "platinum"}))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if len(got) != 1 || got[0] != "stable" {
		t.Errorf("expected only stable for platinum, got %v", got)
	}
}

func TestTargetMatches_CommaORAndCaseInsensitive(t *testing.T) {
	conds := map[string]string{"tier": "gold,platinum", "region": "cn"}

	if !targetMatches(conds, nil, map[string]string{"tier": "gold", "region": "cn"}) {
		t.Error("expected gold/cn to match")
	}
	if !targetMatches(conds, nil, map[string]string{"tier": "PLATINUM", "region": "CN"}) {
		t.Error("expected case-insensitive match")
	}
	if targetMatches(conds, nil, map[string]string{"tier": "bronze", "region": "cn"}) {
		t.Error("bronze must not match")
	}
	if targetMatches(conds, nil, map[string]string{"tier": "gold"}) {
		t.Error("missing region must not match")
	}
}

func TestTargetMatches_StructuredOperators(t *testing.T) {
	eq := domainRouting.ConditionRule{Key: "tier", Operator: "eq", Value: "gold"}
	ne := domainRouting.ConditionRule{Key: "env", Operator: "ne", Value: "prod"}
	exists := domainRouting.ConditionRule{Key: "canary", Operator: "exists"}
	inList := domainRouting.ConditionRule{Key: "region", Operator: "in", Value: []any{"cn", "sg"}}
	inCSV := domainRouting.ConditionRule{Key: "team", Operator: "in", Value: "search,ads"}

	if !targetMatches(nil, []domainRouting.ConditionRule{eq}, map[string]string{"tier": "gold"}) {
		t.Error("eq should match")
	}
	if targetMatches(nil, []domainRouting.ConditionRule{eq}, map[string]string{"tier": "silver"}) {
		t.Error("eq must not match different value")
	}
	if !targetMatches(nil, []domainRouting.ConditionRule{ne}, map[string]string{"env": "staging"}) {
		t.Error("ne should match different value")
	}
	if targetMatches(nil, []domainRouting.ConditionRule{ne}, map[string]string{"env": "prod"}) {
		t.Error("ne must not match equal value")
	}
	if !targetMatches(nil, []domainRouting.ConditionRule{exists}, map[string]string{"canary": "true"}) {
		t.Error("exists should match present attribute")
	}
	if targetMatches(nil, []domainRouting.ConditionRule{exists}, map[string]string{}) {
		t.Error("exists must not match missing attribute")
	}
	if !targetMatches(nil, []domainRouting.ConditionRule{inList}, map[string]string{"region": "SG"}) {
		t.Error("in should match list member (case-insensitive)")
	}
	if targetMatches(nil, []domainRouting.ConditionRule{inList}, map[string]string{"region": "us"}) {
		t.Error("in must not match non-member")
	}
	if !targetMatches(nil, []domainRouting.ConditionRule{inCSV}, map[string]string{"team": "ads"}) {
		t.Error("in should match comma-separated value")
	}
	if targetMatches(nil, []domainRouting.ConditionRule{{Key: "x", Operator: "unknown"}}, map[string]string{"x": "1"}) {
		t.Error("unknown operator must fail closed")
	}
}

func TestBuildRouteTargets(t *testing.T) {
	targets := []domainRouting.Target{
		{ProviderID: "p1", ModelID: "m1", Priority: 1, Weight: 90},
		{ProviderID: "p2", ModelID: "m1", Priority: 2, Weight: 10, Conditions: map[string]string{"tier": "gold"}},
	}
	got := BuildRouteTargets(targets)
	if len(got) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(got))
	}
	if got[0].ProviderID != "p1" || got[0].UpstreamModel != "m1" || got[0].Weight != 90 {
		t.Errorf("target 0 mismatch: %+v", got[0])
	}
	if got[1].Conditions["tier"] != "gold" {
		t.Errorf("conditions not preserved: %+v", got[1])
	}
}
