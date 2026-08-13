package handler

import (
	"encoding/json"
	"net/http"

	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/betta-labs/bettagate/internal/routing"
	"github.com/go-chi/chi/v5"
)

type RoutingHandler struct {
	repo     *postgres.RoutingRepository
	resolver routing.Resolver
}

func NewRoutingHandler(repo *postgres.RoutingRepository, resolver routing.Resolver) *RoutingHandler {
	return &RoutingHandler{
		repo:     repo,
		resolver: resolver,
	}
}

type createRoutingRuleRequest struct {
	OrgID      string                 `json:"organization_id"`
	Name       *string                `json:"name,omitempty"`
	MatchModel string                 `json:"match_model"`
	Strategy   domainRouting.Strategy `json:"strategy"`
	Targets    []domainRouting.Target `json:"targets"`
}

func (h *RoutingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRoutingRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	if req.OrgID == "" {
		req.OrgID = defaultOrgID
	}
	if req.MatchModel == "" || len(req.Targets) == 0 {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "match_model and targets are required", "missing_parameters")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID

	if req.Strategy == "" {
		req.Strategy = domainRouting.StrategyExplicit
	}

	rule := &domainRouting.Rule{
		OrgID:      req.OrgID,
		Name:       req.Name,
		MatchModel: req.MatchModel,
		Strategy:   req.Strategy,
		Targets:    req.Targets,
		Status:     "active",
	}

	if err := h.repo.Create(r.Context(), rule); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}

	// Hot reload rule in memory resolver
	if h.resolver != nil {
		routeTargets := make([]routing.RouteTarget, len(req.Targets))
		for i, t := range req.Targets {
			routeTargets[i] = routing.RouteTarget{
				ProviderID:    t.ProviderID,
				ModelID:       t.ModelID,
				UpstreamModel: t.ModelID,
				Priority:      t.Priority,
				Weight:        t.Weight,
				Conditions:    t.Conditions,
			}
		}
		h.resolver.RegisterRule(rule, routeTargets)
	}

	normalize.WriteJSON(w, http.StatusCreated, rule)
}

func (h *RoutingHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainRouting.Rule{}})
		return
	}
	rules, err := h.repo.ListAll(r.Context())
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if rules == nil {
		rules = []*domainRouting.Rule{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": rules})
}

func (h *RoutingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ruleID := chi.URLParam(r, "id")
	if ruleID == "" {
		ruleID = r.URL.Query().Get("id")
	}
	if ruleID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "id query parameter is required", "missing_id")
		return
	}

	rule, err := h.repo.GetByID(r.Context(), ruleID)
	if err != nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", err.Error(), "not_found")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, rule)
}

func (h *RoutingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ruleID := chi.URLParam(r, "id")
	if ruleID == "" {
		ruleID = r.URL.Query().Get("id")
	}
	if ruleID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "id parameter is required", "missing_id")
		return
	}

	// Resolve the rule first so the in-memory resolver can be invalidated for
	// the exact (org, match_model) key after the DB row is gone.
	var orgID, matchModel string
	if h.repo != nil {
		if existing, err := h.repo.GetByID(r.Context(), ruleID); err == nil && existing != nil {
			orgID = existing.OrgID
			matchModel = existing.MatchModel
		}
	}

	if err := h.repo.Delete(r.Context(), ruleID); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "delete_failed")
		return
	}

	if h.resolver != nil && matchModel != "" {
		h.resolver.UnregisterRule(orgID, matchModel)
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": ruleID})
}

type updateRoutingRuleRequest struct {
	OrgID      string                 `json:"organization_id,omitempty"`
	Name       *string                `json:"name,omitempty"`
	MatchModel string                 `json:"match_model"`
	Strategy   domainRouting.Strategy `json:"strategy"`
	Targets    []domainRouting.Target `json:"targets"`
	Status     string                 `json:"status,omitempty"`
}

func (h *RoutingHandler) Update(w http.ResponseWriter, r *http.Request) {
	ruleID := chi.URLParam(r, "id")
	if ruleID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "id parameter is required", "missing_id")
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "routing repository unavailable", "unavailable")
		return
	}

	var req updateRoutingRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.MatchModel == "" || len(req.Targets) == 0 {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "match_model and targets are required", "missing_parameters")
		return
	}

	existing, err := h.repo.GetByID(r.Context(), ruleID)
	if err != nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "routing rule not found", "not_found")
		return
	}
	if req.OrgID == "" {
		req.OrgID = existing.OrgID
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), req.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have write access to this organization", "forbidden")
		return
	}
	if req.Strategy == "" {
		req.Strategy = existing.Strategy
	}
	if req.Status == "" {
		req.Status = existing.Status
	}

	rule := &domainRouting.Rule{
		ID:         ruleID,
		OrgID:      req.OrgID,
		Name:       req.Name,
		MatchModel: req.MatchModel,
		Strategy:   req.Strategy,
		Targets:    req.Targets,
		Status:     req.Status,
	}

	if err := h.repo.Update(r.Context(), rule); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "update_failed")
		return
	}

	// Hot reload: remove the previous in-memory route, then register the new one.
	if h.resolver != nil {
		h.resolver.UnregisterRule(existing.OrgID, existing.MatchModel)
		routeTargets := make([]routing.RouteTarget, len(req.Targets))
		for i, t := range req.Targets {
			routeTargets[i] = routing.RouteTarget{
				ProviderID:    t.ProviderID,
				ModelID:       t.ModelID,
				UpstreamModel: t.ModelID,
				Priority:      t.Priority,
				Weight:        t.Weight,
				Conditions:    t.Conditions,
			}
		}
		h.resolver.RegisterRule(rule, routeTargets)
	}

	normalize.WriteJSON(w, http.StatusOK, rule)
}
