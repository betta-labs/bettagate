package handler

import (
	"encoding/json"
	"net/http"

	domainOrg "github.com/betta-labs/bettagate/internal/domain/organization"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type OrganizationHandler struct {
	repo *postgres.OrganizationRepository
}

func NewOrganizationHandler(repo *postgres.OrganizationRepository) *OrganizationHandler {
	return &OrganizationHandler{repo: repo}
}

type upsertOrganizationRequest struct {
	Name     string         `json:"name"`
	Slug     string         `json:"slug"`
	Status   string         `json:"status,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

func (h *OrganizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req upsertOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.Name == "" || req.Slug == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name and slug are required", "missing_parameters")
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "organization repository unavailable", "unavailable")
		return
	}

	org := &domainOrg.Organization{Name: req.Name, Slug: req.Slug, Status: req.Status, Metadata: req.Metadata}
	if err := h.repo.Create(r.Context(), org); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusCreated, org)
}

func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainOrg.Organization{}})
		return
	}
	orgs, err := h.repo.List(r.Context())
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if orgs == nil {
		orgs = []*domainOrg.Organization{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": orgs})
}

func (h *OrganizationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "organization repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	org, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if org == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "organization not found", "not_found")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, org)
}

func (h *OrganizationHandler) Update(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "organization repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	var req upsertOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	org := &domainOrg.Organization{ID: id, Name: req.Name, Slug: req.Slug, Status: req.Status, Metadata: req.Metadata}
	if err := h.repo.Update(r.Context(), org); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "update_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, org)
}

func (h *OrganizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "organization repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(r.Context(), id); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "delete_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}
