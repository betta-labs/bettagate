package handler

import (
	"encoding/json"
	"net/http"

	domainProvider "github.com/betta-labs/bettagate/internal/domain/provider"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type ProviderHandler struct {
	repo *postgres.ProviderRepository
}

func NewProviderHandler(repo *postgres.ProviderRepository) *ProviderHandler {
	return &ProviderHandler{repo: repo}
}

type createProviderRequest struct {
	OrgID   string                      `json:"organization_id"`
	Name    string                      `json:"name"`
	Type    domainProvider.ProviderType `json:"type"`
	BaseURL string                      `json:"base_url"`
	APIKey  string                      `json:"api_key"`
}

func (h *ProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	if req.OrgID == "" {
		req.OrgID = defaultOrgID
	}
	if req.Name == "" || req.BaseURL == "" || req.APIKey == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name, base_url and api_key are required", "missing_parameters")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "provider repository unavailable", "unavailable")
		return
	}

	p := &domainProvider.Provider{
		OrgID:   req.OrgID,
		Name:    req.Name,
		Type:    req.Type,
		BaseURL: req.BaseURL,
		Status:  "active",
	}

	if err := h.repo.Create(r.Context(), p); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}

	if err := h.repo.SaveCredential(r.Context(), p.ID, req.APIKey); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "failed to encrypt and save provider credential", "credential_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusCreated, p)
}

func (h *ProviderHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainProvider.Provider{}})
		return
	}
	var providers []*domainProvider.Provider
	var err error

	allowedOrgs, all := adminOrgScope(r)
	if all {
		providers, err = h.repo.ListAll(r.Context())
	} else {
		for _, orgID := range allowedOrgs {
			orgProviders, orgErr := h.repo.ListByOrgID(r.Context(), orgID)
			if orgErr != nil {
				err = orgErr
				break
			}
			providers = append(providers, orgProviders...)
		}
	}

	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	if providers == nil {
		providers = []*domainProvider.Provider{}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"data": providers,
	})
}

func (h *ProviderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "provider id is required", "missing_id")
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "provider repository unavailable", "unavailable")
		return
	}
	if existing, getErr := h.repo.GetByID(r.Context(), id); getErr == nil && existing != nil {
		if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
			normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
				"you do not have write access to this organization", "forbidden")
			return
		}
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "delete_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}

type updateProviderRequest struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Status  string `json:"status"`
	APIKey  string `json:"api_key,omitempty"`
}

func (h *ProviderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "provider id is required", "missing_id")
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "provider repository unavailable", "unavailable")
		return
	}

	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "provider not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have write access to this organization", "forbidden")
		return
	}

	var req updateProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.BaseURL != "" {
		existing.BaseURL = req.BaseURL
	}
	if req.Status != "" {
		existing.Status = req.Status
	}

	if err := h.repo.Update(r.Context(), existing); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "update_failed")
		return
	}

	if req.APIKey != "" {
		if err := h.repo.SaveCredential(r.Context(), existing.ID, req.APIKey); err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "failed to update credential", "credential_failed")
			return
		}
	}

	normalize.WriteJSON(w, http.StatusOK, existing)
}
