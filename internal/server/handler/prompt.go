package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	domainPrompt "github.com/betta-labs/bettagate/internal/domain/prompt"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type PromptHandler struct {
	repo *postgres.PromptRepository
}

func NewPromptHandler(repo *postgres.PromptRepository) *PromptHandler {
	return &PromptHandler{repo: repo}
}

type createPromptRequest struct {
	Name        string   `json:"name"`
	Template    string   `json:"template"`
	Variables   []string `json:"variables,omitempty"`
	Description *string  `json:"description,omitempty"`
	Status      string   `json:"status,omitempty"`
}

func (h *PromptHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createPromptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.Name == "" || req.Template == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name and template are required", "missing_parameters")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, "")
	if !ok {
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "prompt repository unavailable", "unavailable")
		return
	}

	p := &domainPrompt.Prompt{
		OrgID: orgID, Name: req.Name, Description: req.Description, Status: req.Status,
	}
	if err := h.repo.Create(r.Context(), p, req.Template, req.Variables); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "create_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusCreated, p)
}

func (h *PromptHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainPrompt.Prompt{}})
		return
	}
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have access to this organization", "forbidden")
		return
	}
	prompts, err := h.repo.ListByOrg(r.Context(), orgID)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if prompts == nil {
		prompts = []*domainPrompt.Prompt{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": prompts})
}

func (h *PromptHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "prompt repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	p, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if p == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "prompt not found", "not_found")
		return
	}
	if !gwMiddleware.OrgAllowed(r.Context(), p.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have access to this organization", "forbidden")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, p)
}

type addPromptVersionRequest struct {
	Template  string   `json:"template"`
	Variables []string `json:"variables,omitempty"`
}

func (h *PromptHandler) AddVersion(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "prompt repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "prompt not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have write access to this organization", "forbidden")
		return
	}
	var req addPromptVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.Template == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "template is required", "missing_parameters")
		return
	}
	version, err := h.repo.AddVersion(r.Context(), id, req.Template, req.Variables, gwMiddleware.AdminUserIDFromContext(r.Context()))
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "add_version_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusCreated, version)
}

func (h *PromptHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainPrompt.PromptVersion{}})
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "prompt not found", "not_found")
		return
	}
	if !gwMiddleware.OrgAllowed(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have access to this organization", "forbidden")
		return
	}
	versions, err := h.repo.ListVersions(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if versions == nil {
		versions = []*domainPrompt.PromptVersion{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": versions})
}

func (h *PromptHandler) GetVersion(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "prompt repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	versionStr := chi.URLParam(r, "version")
	version, err := strconv.Atoi(versionStr)
	if err != nil || version <= 0 {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid version", "invalid_version")
		return
	}
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "prompt not found", "not_found")
		return
	}
	if !gwMiddleware.OrgAllowed(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have access to this organization", "forbidden")
		return
	}
	v, err := h.repo.GetVersion(r.Context(), id, version)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if v == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "version not found", "not_found")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, v)
}

type updatePromptRequest struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      string  `json:"status,omitempty"`
}

func (h *PromptHandler) Update(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "prompt repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "prompt not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have write access to this organization", "forbidden")
		return
	}
	var req updatePromptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	updated := &domainPrompt.Prompt{ID: id, Name: req.Name, Description: req.Description, Status: req.Status}
	if err := h.repo.Update(r.Context(), updated); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "update_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, updated)
}

func (h *PromptHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "prompt repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "prompt not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have write access to this organization", "forbidden")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "delete_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}
