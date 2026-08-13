package handler

import (
	"encoding/json"
	"net/http"

	domainBudget "github.com/betta-labs/bettagate/internal/domain/budget"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
)

type BudgetHandler struct {
	repo *postgres.BudgetRepository
	// InvalidateCache is called after any mutation so the data plane picks up
	// budget changes without waiting for the cache TTL.
	InvalidateCache func(orgID string)
}

func NewBudgetHandler(repo *postgres.BudgetRepository, invalidate func(orgID string)) *BudgetHandler {
	return &BudgetHandler{repo: repo, InvalidateCache: invalidate}
}

type upsertBudgetRequest struct {
	OrgID        string   `json:"organization_id"`
	MonthlyLimit float64  `json:"monthly_limit_usd"`
	SoftRatio    *float64 `json:"soft_ratio,omitempty"`
	Status       string   `json:"status,omitempty"`
}

func (h *BudgetHandler) Get(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainBudget.Budget{}})
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainBudget.Budget{}, "note": "budget is scoped to an organization"})
		return
	}

	b, err := h.repo.GetByOrgID(r.Context(), orgID)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if b == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainBudget.Budget{}})
		return
	}
	normalize.WriteJSON(w, http.StatusOK, b)
}

func (h *BudgetHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "budget repository unavailable", "unavailable")
		return
	}

	var req upsertBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.OrgID == "" || req.OrgID == "*" {
		req.OrgID = defaultOrgID
	}
	orgID, ok := resolveWritableOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID

	b := &domainBudget.Budget{
		OrgID:        req.OrgID,
		MonthlyLimit: req.MonthlyLimit,
		Status:       req.Status,
	}
	if req.SoftRatio != nil {
		b.SoftRatio = *req.SoftRatio
	}

	out, err := h.repo.Upsert(r.Context(), b)
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "upsert_failed")
		return
	}

	if h.InvalidateCache != nil {
		h.InvalidateCache(req.OrgID)
	}
	normalize.WriteJSON(w, http.StatusOK, out)
}

func (h *BudgetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "budget repository unavailable", "unavailable")
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "organization_id is required", "missing_parameters")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have write access to this organization", "forbidden")
		return
	}

	if err := h.repo.Delete(r.Context(), orgID); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "delete_failed")
		return
	}
	if h.InvalidateCache != nil {
		h.InvalidateCache(orgID)
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "organization_id": orgID})
}
