package handler

import (
	"encoding/json"
	"net/http"

	domainProject "github.com/betta-labs/bettagate/internal/domain/project"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type ProjectHandler struct {
	repo *postgres.ProjectRepository
}

func NewProjectHandler(repo *postgres.ProjectRepository) *ProjectHandler {
	return &ProjectHandler{repo: repo}
}

type upsertProjectRequest struct {
	Name        string         `json:"name"`
	Type        *string        `json:"type,omitempty"`
	Description *string        `json:"description,omitempty"`
	Status      string         `json:"status,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req upsertProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.Name == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name is required", "missing_parameters")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, "")
	if !ok {
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "project repository unavailable", "unavailable")
		return
	}
	p := &domainProject.Project{
		OrgID: orgID, Name: req.Name, Type: req.Type, Description: req.Description,
		Status: req.Status, Metadata: req.Metadata,
	}
	if err := h.repo.Create(r.Context(), p); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "create_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusCreated, p)
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainProject.Project{}})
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
	projects, err := h.repo.ListByOrgID(r.Context(), orgID)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if projects == nil {
		projects = []*domainProject.Project{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": projects})
}

func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "project repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	p, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if p == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "project not found", "not_found")
		return
	}
	if !gwMiddleware.OrgAllowed(r.Context(), p.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have access to this organization", "forbidden")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, p)
}

func (h *ProjectHandler) canManageProject(r *http.Request, projectID, orgID string) bool {
	if gwMiddleware.OrgCanWrite(r.Context(), orgID) {
		return true
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) || h.repo == nil {
		return false
	}
	userID := gwMiddleware.AdminUserIDFromContext(r.Context())
	if userID == "" {
		return false
	}
	members, err := h.repo.ListMembers(r.Context(), projectID)
	if err != nil {
		return false
	}
	for _, m := range members {
		if m != nil && m.UserID == userID && m.Role == "leader" {
			return true
		}
	}
	return false
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "project repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "project not found", "not_found")
		return
	}
	if !h.canManageProject(r, id, existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "org admin or project leader role required", "forbidden")
		return
	}
	var req upsertProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	updated := &domainProject.Project{
		ID: id, Name: req.Name, Type: req.Type, Description: req.Description,
		Status: req.Status, Metadata: req.Metadata,
	}
	if err := h.repo.Update(r.Context(), updated); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "update_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, updated)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "project repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "project not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have write access to this organization", "forbidden")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "delete_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}

type projectMemberRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

func (h *ProjectHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "project repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, gErr := h.repo.GetByID(r.Context(), id)
	if gErr != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "project not found", "not_found")
		return
	}
	if !h.canManageProject(r, id, existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "org admin or project leader role required", "forbidden")
		return
	}
	var req projectMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.UserID == "" || req.Role == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "user_id and role are required", "missing_parameters")
		return
	}
	if err := h.repo.AddMember(r.Context(), id, req.UserID, req.Role); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "add_member_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *ProjectHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "project repository unavailable", "unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	existing, gErr := h.repo.GetByID(r.Context(), id)
	if gErr != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "project not found", "not_found")
		return
	}
	if !h.canManageProject(r, id, existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "org admin or project leader role required", "forbidden")
		return
	}
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		userID = r.URL.Query().Get("user_id")
	}
	if userID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "user_id is required", "missing_id")
		return
	}
	if err := h.repo.RemoveMember(r.Context(), id, userID); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "remove_member_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *ProjectHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	members, err := h.repo.ListMembers(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if members == nil {
		members = []*domainProject.ProjectMember{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": members})
}
