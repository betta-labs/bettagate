package routing

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/betta-labs/bettagate/internal/domain/routing"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type RouteTarget struct {
	ProviderID    string `json:"provider_id"`
	ModelID       string `json:"model_id"`
	UpstreamModel string `json:"upstream_model"`
	Priority      int    `json:"priority"` // Lower number = higher priority
	Weight        int    `json:"weight"`   // Higher number = higher weight among same priority
}

type ResolvedRoute struct {
	OrgID      string           `json:"organization_id"`
	MatchModel string           `json:"match_model"`
	Strategy   routing.Strategy `json:"strategy"`
	Targets    []RouteTarget    `json:"targets"`
}

func (r *ResolvedRoute) PrimaryTarget() (*RouteTarget, error) {
	if len(r.Targets) == 0 {
		return nil, normalize.ErrNoHealthyUpstream
	}
	return &r.Targets[0], nil
}

type Resolver interface {
	Resolve(ctx context.Context, orgID string, modelAlias string) (*ResolvedRoute, error)
	RegisterRule(rule *routing.Rule, targets []RouteTarget)
}

type MemoryResolver struct {
	mu    sync.RWMutex
	rules map[string]map[string]*ResolvedRoute // orgID -> (matchModel -> ResolvedRoute)
}

func NewMemoryResolver() *MemoryResolver {
	return &MemoryResolver{
		rules: make(map[string]map[string]*ResolvedRoute),
	}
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
		if route, ok := orgRules[modelAlias]; ok {
			return route, nil
		}
		if route, ok := orgRules["*"]; ok {
			return route, nil
		}
	}

	// 2. Fallback to global wildcard org ("*") rules
	if globalRules, ok := r.rules["*"]; ok {
		if route, ok := globalRules[modelAlias]; ok {
			return route, nil
		}
		if route, ok := globalRules["*"]; ok {
			return route, nil
		}
	}

	return nil, normalize.ErrModelNotFound
}
