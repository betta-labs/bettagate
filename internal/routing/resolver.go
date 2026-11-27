package routing

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/domain/routing"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

// ModelAlias is the OpenAI-compatible /v1/models list entry for a client-facing
// model alias (a routing rule's match_model). Clients may put `id` in the
// `model` field of /v1/chat/completions.
type ModelAlias struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// ListMatchModels returns the deduplicated, sorted set of client-facing model
// aliases resolvable for the given organization. It merges org-specific rules
// with the global wildcard ("*") rules. The wildcard alias "*" itself is
// excluded since it is not a concrete model name.
func (r *MemoryResolver) ListMatchModels(orgID string) []ModelAlias {
	r.mu.RLock()
	defer r.mu.RUnlock()

	seen := make(map[string]bool)
	var out []ModelAlias

	add := func(rules map[string]*ResolvedRoute) {
		for alias := range rules {
			if alias == "" || alias == "*" {
				continue
			}
			if seen[alias] {
				continue
			}
			seen[alias] = true
			out = append(out, ModelAlias{
				ID:      alias,
				Object:  "model",
				Created: time.Now().Unix(),
				OwnedBy: "bettagate",
			})
		}
	}

	if orgID != "" {
		if rules, ok := r.rules[orgID]; ok {
			add(rules)
		}
	}
	if rules, ok := r.rules["*"]; ok {
		add(rules)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

type RouteTarget struct {
	ProviderID     string                  `json:"provider_id"`
	ModelID        string                  `json:"model_id"`
	UpstreamModel  string                  `json:"upstream_model"`
	Priority       int                     `json:"priority"` // Lower number = higher priority
	Weight         int                     `json:"weight"`   // Higher number = higher weight among same priority
	Conditions     map[string]string       `json:"conditions,omitempty"`
	ConditionRules []routing.ConditionRule `json:"condition_rules,omitempty"`
	Status         string                  `json:"status,omitempty"`
	MaxConcurrency int                     `json:"max_concurrency,omitempty"`
	Metadata       map[string]any          `json:"metadata,omitempty"`
}

type ResolvedRoute struct {
	OrgID      string           `json:"organization_id"`
	MatchModel string           `json:"match_model"`
	Strategy   routing.Strategy `json:"strategy"`
	Targets    []RouteTarget    `json:"targets"`
}

// BuildRouteTargets converts domain routing targets into resolver targets,
// preserving conditions for conditional routing / canary.
func BuildRouteTargets(targets []routing.Target) []RouteTarget {
	out := make([]RouteTarget, 0, len(targets))
	for _, t := range targets {
		out = append(out, RouteTarget{
			ProviderID:     t.ProviderID,
			ModelID:        t.ModelID,
			UpstreamModel:  t.ModelID,
			Priority:       t.Priority,
			Weight:         t.Weight,
			Conditions:     t.Conditions,
			ConditionRules: t.ConditionRules,
			Status:         t.Status,
			MaxConcurrency: t.MaxConcurrency,
			Metadata:       t.Metadata,
		})
	}
	return out
}

func (r *ResolvedRoute) PrimaryTarget() (*RouteTarget, error) {
	if len(r.Targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}
	return &r.Targets[0], nil
}

type Resolver interface {
	Resolve(ctx context.Context, orgID string, modelAlias string) (*ResolvedRoute, error)
	// ResolveWithMetadata resolves a route honoring request attributes
	// (e.g. tier/canary headers) for conditional routing.
	ResolveWithMetadata(ctx context.Context, orgID, modelAlias string, attrs map[string]string) (*ResolvedRoute, error)
	RegisterRule(rule *routing.Rule, targets []RouteTarget)
	// UnregisterRule removes a previously registered rule from memory so
	// deletions take effect immediately instead of waiting for a restart.
	UnregisterRule(orgID, matchModel string)
	// RecordLatency reports a successful request latency for a provider.
	RecordLatency(providerID string, latency time.Duration)
}

type MemoryResolver struct {
	mu        sync.RWMutex
	rules     map[string]map[string]*ResolvedRoute // orgID -> (matchModel -> ResolvedRoute)
	selectors map[routing.Strategy]Selector
	latencies *LatencyRegistry
}

func NewMemoryResolver() *MemoryResolver {
	latencies := NewLatencyRegistry(nil)
	return &MemoryResolver{
		rules:     make(map[string]map[string]*ResolvedRoute),
		latencies: latencies,
		selectors: map[routing.Strategy]Selector{
			routing.StrategyExplicit:     &PrioritySelector{},
			routing.StrategyFailover:     &PrioritySelector{},
			routing.StrategyWeighted:     NewSmoothWeightedSelector(),
			routing.StrategyRoundRobin:   NewSmoothWeightedSelector(),
			routing.StrategyCanary:       NewCanaryWeightedSelector(),
			routing.StrategyLeastLatency: &LeastLatencySelector{latencies: latencies},
		},
	}
}

func (r *MemoryResolver) SetLatencyStore(store LatencyStore) {
	r.latencies.store = store
	if s, ok := r.selectors[routing.StrategyLeastLatency].(*LeastLatencySelector); ok {
		s.latencies = r.latencies
	}
}

func (r *MemoryResolver) RecordLatency(providerID string, latency time.Duration) {
	r.latencies.RecordLatency(providerID, latency)
}

func (r *MemoryResolver) GetLatencyRegistry() *LatencyRegistry {
	return r.latencies
}

func (r *MemoryResolver) RegisterRule(rule *routing.Rule, targets []RouteTarget) {
	if rule == nil || rule.OrgID == "" || rule.MatchModel == "" {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	orgRules, ok := r.rules[rule.OrgID]
	if !ok {
		orgRules = make(map[string]*ResolvedRoute)
		r.rules[rule.OrgID] = orgRules
	}

	// Sort targets by Priority (ascending), then Weight (descending)
	sortedTargets := make([]RouteTarget, len(targets))
	copy(sortedTargets, targets)

	sort.SliceStable(sortedTargets, func(i, j int) bool {
		if sortedTargets[i].Priority != sortedTargets[j].Priority {
			return sortedTargets[i].Priority < sortedTargets[j].Priority
		}
		return sortedTargets[i].Weight > sortedTargets[j].Weight
	})

	orgRules[rule.MatchModel] = &ResolvedRoute{
		OrgID:      rule.OrgID,
		MatchModel: rule.MatchModel,
		Strategy:   rule.Strategy,
		Targets:    sortedTargets,
	}
}

// UnregisterRule removes the in-memory route for the given org/model alias.
func (r *MemoryResolver) UnregisterRule(orgID, matchModel string) {
	if orgID == "" || matchModel == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if orgRules, ok := r.rules[orgID]; ok {
		delete(orgRules, matchModel)
		if len(orgRules) == 0 {
			delete(r.rules, orgID)
		}
	}
}

// RegisterResolvedRoute directly registers a pre-built ResolvedRoute (e.g., loaded from DB).
// The OrgID is taken from the route's MatchModel scope. Used for bulk startup seeding.
func (r *MemoryResolver) RegisterResolvedRoute(route *ResolvedRoute) {
	if route == nil || route.MatchModel == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	orgID := route.OrgID
	if orgID == "" {
		orgID = "*"
	}
	orgRules, ok := r.rules[orgID]
	if !ok {
		orgRules = make(map[string]*ResolvedRoute)
		r.rules[orgID] = orgRules
	}
	orgRules[route.MatchModel] = route
}

func (r *MemoryResolver) Resolve(ctx context.Context, orgID string, modelAlias string) (*ResolvedRoute, error) {
	return r.ResolveWithMetadata(ctx, orgID, modelAlias, nil)
}

// ResolveWithMetadata returns the route for the model alias, with targets
// filtered to those whose conditions match the request attributes. Targets
// without conditions always match.
func (r *MemoryResolver) ResolveWithMetadata(ctx context.Context, orgID, modelAlias string, attrs map[string]string) (*ResolvedRoute, error) {
	if orgID == "" {
		return nil, fmt.Errorf("routing: orgID is required")
	}
	if modelAlias == "" {
		return nil, normalize.ErrMissingModel
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// 1. Try exact org rules
	if orgRules, ok := r.rules[orgID]; ok {
		if route, ok := r.findBestMatch(orgRules, modelAlias); ok {
			return r.filterConditions(route, attrs), nil
		}
	}

	// 2. Fallback to global wildcard org ("*") rules
	if globalRules, ok := r.rules["*"]; ok {
		if route, ok := r.findBestMatch(globalRules, modelAlias); ok {
			return r.filterConditions(route, attrs), nil
		}
	}

	return nil, normalize.ErrModelNotFound
}

func (r *MemoryResolver) findBestMatch(rules map[string]*ResolvedRoute, alias string) (*ResolvedRoute, bool) {
	// 1. Exact match
	if route, ok := rules[alias]; ok {
		return route, true
	}

	// 2. Wildcard match (e.g. gpt-4o*)
	// We sort keys to ensure deterministic matching (longest prefix wins)
	var keys []string
	for k := range rules {
		if strings.HasSuffix(k, "*") && k != "*" {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })

	for _, k := range keys {
		prefix := strings.TrimSuffix(k, "*")
		if strings.HasPrefix(alias, prefix) {
			return rules[k], true
		}
	}

	// 3. Catch-all wildcard
	if route, ok := rules["*"]; ok {
		return route, true
	}

	return nil, false
}

// filterConditions returns a copy of the route containing only targets whose
// conditions match the request attributes. The original route is untouched so
// the same registered route can serve different attribute sets concurrently.
func (r *MemoryResolver) filterConditions(route *ResolvedRoute, attrs map[string]string) *ResolvedRoute {
	if route == nil || len(route.Targets) == 0 {
		return route
	}
	hasConditions := false
	for _, t := range route.Targets {
		if len(t.Conditions) > 0 {
			hasConditions = true
			break
		}
	}
	if !hasConditions {
		return route
	}

	filtered := make([]RouteTarget, 0, len(route.Targets))
	for _, t := range route.Targets {
		if targetMatches(t.Conditions, t.ConditionRules, attrs) {
			filtered = append(filtered, t)
		}
	}
	cp := *route
	cp.Targets = filtered
	return &cp
}

// targetMatches reports whether every condition (map or structured rule)
// matches the request attributes. Comma-separated condition values act as OR.
func targetMatches(conditions map[string]string, rules []routing.ConditionRule, attrs map[string]string) bool {
	for key, expected := range conditions {
		actual, ok := attrs[key]
		if !ok {
			return false
		}
		matched := false
		for _, want := range strings.Split(expected, ",") {
			if strings.EqualFold(strings.TrimSpace(want), strings.TrimSpace(actual)) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	for _, rule := range rules {
		actual, ok := attrs[rule.Key]
		switch rule.Operator {
		case "", "eq":
			if !ok || !strings.EqualFold(strings.TrimSpace(actual), strings.TrimSpace(fmt.Sprint(rule.Value))) {
				return false
			}
		case "ne":
			if ok && strings.EqualFold(strings.TrimSpace(actual), strings.TrimSpace(fmt.Sprint(rule.Value))) {
				return false
			}
		case "exists":
			if !ok {
				return false
			}
		case "in":
			if !ok || !containsFold(ruleValues(rule.Value), actual) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func ruleValues(v any) []string {
	switch t := v.(type) {
	case string:
		var out []string
		for _, s := range strings.Split(t, ",") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, fmt.Sprint(item))
		}
		return out
	default:
		return nil
	}
}

func containsFold(values []string, want string) bool {
	for _, v := range values {
		if strings.EqualFold(strings.TrimSpace(v), strings.TrimSpace(want)) {
			return true
		}
	}
	return false
}
