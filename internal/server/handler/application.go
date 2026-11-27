package handler

import (
	"encoding/json"
	"net/http"

	domainApp "github.com/betta-labs/bettagate/internal/domain/application"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type ApplicationHandler struct {
	repo *postgres.ApplicationRepository
}

func NewApplicationHandler(repo *postgres.ApplicationRepository) *ApplicationHandler {
	return &ApplicationHandler{repo: repo}
}

type upsertApplicationRequest struct {
	OrgID            string         `json:"organization_id"`
	Name             string         `json:"name"`
	Type             *string        `json:"type,omitempty"`
	Description      *string        `json:"description,omitempty"`
	Status           string         `json:"status,omitempty"`
	MonthlyBudgetUSD *float64       `json:"monthly_budget_usd,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
}

func (h *ApplicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req upsertApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.OrgID == "" || req.OrgID == "*" {
		req.OrgID = defaultOrgID
	}
	if req.Name == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name is required", "missing_parameters")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "application repository unavailable", "unavailable")
		return
	}

	app := &domainApp.Application{
		OrgID: req.OrgID, Name: req.Name, Type: req.Type, Description: req.Description,
		Status: req.Status, MonthlyBudgetUSD: req.MonthlyBudgetUSD, Metadata: req.Metadata,
	}
	if err := h.repo.Create(r.Context(), app); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusCreated, app)
}

func (h *ApplicationHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainApp.Application{}})
		return
	}
	var apps []*domainApp.Application
	var err error
	allowedOrgs, all := adminOrgScope(r)
	if all {
		apps, err = h.repo.ListAll(r.Context())
	} else {
		for _, orgID := range allowedOrgs {
			orgApps, orgErr := h.repo.ListByOrgID(r.Context(), orgID)
			if orgErr != nil {
				err = orgErr
				break
			}
			apps = append(apps, orgApps...)
		}
	}
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if apps == nil {
		apps = []*domainApp.Application{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": apps})
}

func (h *ApplicationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "application repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	app, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if app == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "application not found", "not_found")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, app)
}

func (h *ApplicationHandler) Update(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "application repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, gErr := h.repo.GetByID(r.Context(), id)
	if gErr != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "application not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "org admin role required for this operation", "forbidden")
		return
	}
	var req upsertApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	app := &domainApp.Application{
		ID: id, Name: req.Name, Type: req.Type, Description: req.Description,
		Status: req.Status, MonthlyBudgetUSD: req.MonthlyBudgetUSD, Metadata: req.Metadata,
	}
	if err := h.repo.Update(r.Context(), app); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "update_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, app)
}

func (h *ApplicationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "application repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, gErr := h.repo.GetByID(r.Context(), id)
	if gErr != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "application not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "org admin role required for this operation", "forbidden")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "delete_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}
