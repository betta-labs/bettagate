package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/betta-labs/bettagate/internal/auth"
	domainAPIKey "github.com/betta-labs/bettagate/internal/domain/apikey"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type APIKeyHandler struct {
	repo              *postgres.APIKeyRepository
	projectRepo       *postgres.ProjectRepository
	resolveDefaultApp func(ctx context.Context, orgID string) (*string, error)
}

func NewAPIKeyHandler(repo *postgres.APIKeyRepository) *APIKeyHandler {
	return &APIKeyHandler{repo: repo}
}

// SetProjectRepository attaches a ProjectRepository for project-member RBAC checks
// when team leaders or members create/manage project-scoped API keys.
func (h *APIKeyHandler) SetProjectRepository(repo *postgres.ProjectRepository) {
	h.projectRepo = repo
}

func (h *APIKeyHandler) canWriteKey(r *http.Request, orgID string, projectID *string, ownerUserID string) bool {
	if gwMiddleware.OrgCanWrite(r.Context(), orgID) {
		return true
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		return false
	}
	role := gwMiddleware.AdminRoleFromContext(r.Context())
	if role == "viewer" || role == "" {
		return false
	}
	userID := gwMiddleware.AdminUserIDFromContext(r.Context())
	if userID != "" && ownerUserID != "" && ownerUserID == userID {
		return true
	}
	if projectID != nil && *projectID != "" && h.projectRepo != nil && userID != "" {
		members, err := h.projectRepo.ListMembers(r.Context(), *projectID)
		if err == nil {
			for _, m := range members {
				if m != nil && m.UserID == userID {
					return true
				}
			}
		}
		return false
	}
	// Personal key creation (no project binding) is allowed for org members.
	return projectID == nil || *projectID == ""
}

// SetDefaultApplicationResolver wires a function that returns the organization's
// default application (creating it lazily). Keys created without an explicit
// application are attached to it so usage attribution never has empty
// application_id.
func (h *APIKeyHandler) SetDefaultApplicationResolver(fn func(ctx context.Context, orgID string) (*string, error)) {
	h.resolveDefaultApp = fn
}

type createAPIKeyRequest struct {
	OrgID            string   `json:"organization_id"`
	AppID            *string  `json:"application_id,omitempty"`
	ProjectID        *string  `json:"project_id,omitempty"`
	Name             string   `json:"name"`
	KeyPrefix        string   `json:"key_prefix,omitempty"`
	MonthlyBudgetUSD *float64 `json:"monthly_budget_usd,omitempty"`
	RPMLimit         *int     `json:"rpm_limit,omitempty"`
	TPMLimit         *int     `json:"tpm_limit,omitempty"`
	MaxConcurrency   *int     `json:"max_concurrency,omitempty"`
	AllowedModels    []string `json:"allowed_models,omitempty"`
	DeniedModels     []string `json:"denied_models,omitempty"`
}

type createAPIKeyResponse struct {
	*domainAPIKey.APIKey
	RawKey string `json:"raw_key"` // Displayed ONCE to creator
}

func (h *APIKeyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createAPIKeyRequest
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
	if !h.canWriteKey(r, req.OrgID, req.ProjectID, "") {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"org admin or project membership required to create this API key", "forbidden")
		return
	}

	rawKey, keyHash, maskedKey, err := auth.GenerateAPIKey(req.KeyPrefix)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "failed to generate API key", "generation_failed")
		return
	}

	prefix := req.KeyPrefix
	if prefix == "" {
		prefix = auth.DefaultKeyPrefix
	}

	appID := req.AppID
	if appID == nil && h.resolveDefaultApp != nil {
		if id, err := h.resolveDefaultApp(r.Context(), req.OrgID); err == nil && id != nil {
			appID = id
		}
	}

	var meta map[string]any
	if callerID := gwMiddleware.AdminUserIDFromContext(r.Context()); callerID != "" {
		meta = map[string]any{"owner_user_id": callerID}
	}

	keyEntity := &domainAPIKey.APIKey{
		OrgID:            req.OrgID,
		AppID:            appID,
		ProjectID:        req.ProjectID,
		Name:             req.Name,
		KeyPrefix:        prefix,
		KeyHash:          keyHash,
		MaskedKey:        maskedKey,
		Status:           "active",
		MonthlyBudgetUSD: req.MonthlyBudgetUSD,
		RPMLimit:         req.RPMLimit,
		TPMLimit:         req.TPMLimit,
		MaxConcurrency:   req.MaxConcurrency,
		AllowedModels:    req.AllowedModels,
		DeniedModels:     req.DeniedModels,
		Metadata:         meta,
	}

	if err := h.repo.Create(r.Context(), keyEntity); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusCreated, createAPIKeyResponse{
		APIKey: keyEntity,
		RawKey: rawKey,
	})
}

func (h *APIKeyHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainAPIKey.APIKey{}})
		return
	}
	var keys []*domainAPIKey.APIKey
	var err error

	allowedOrgs, all := adminOrgScope(r)
	if all {
		keys, err = h.repo.ListAll(r.Context())
	} else {
		for _, orgID := range allowedOrgs {
			orgKeys, orgErr := h.repo.ListByOrgID(r.Context(), orgID)
			if orgErr != nil {
				err = orgErr
				break
			}
			keys = append(keys, orgKeys...)
		}
	}

	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	if keys == nil {
		keys = []*domainAPIKey.APIKey{}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"data": keys,
	})
}

func (h *APIKeyHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	keyID := r.URL.Query().Get("id")
	if keyID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "id query parameter is required", "missing_id")
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "api key repository unavailable", "unavailable")
		return
	}
	existing, err := h.repo.GetByID(r.Context(), keyID)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "api key not found", "not_found")
		return
	}
	ownerID, _ := existing.Metadata["owner_user_id"].(string)
	if !h.canWriteKey(r, existing.OrgID, existing.ProjectID, ownerID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have permission to revoke this API key", "forbidden")
		return
	}

	if err := h.repo.Revoke(r.Context(), keyID); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "revoke_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"message": "API key revoked successfully",
	})
}

type updateAPIKeyRequest struct {
	Name             string   `json:"name,omitempty"`
	MonthlyBudgetUSD *float64 `json:"monthly_budget_usd,omitempty"`
	ProjectID        *string  `json:"project_id,omitempty"`
	ApplicationID    *string  `json:"application_id,omitempty"`
	RPMLimit         *int     `json:"rpm_limit,omitempty"`
	TPMLimit         *int     `json:"tpm_limit,omitempty"`
	MaxConcurrency   *int     `json:"max_concurrency,omitempty"`
	AllowedModels    []string `json:"allowed_models,omitempty"`
	DeniedModels     []string `json:"denied_models,omitempty"`
}

func (h *APIKeyHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "id parameter is required", "missing_id")
		return
	}
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "api key repository unavailable", "unavailable")
		return
	}

	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "api key not found", "not_found")
		return
	}
	ownerID, _ := existing.Metadata["owner_user_id"].(string)
	if !h.canWriteKey(r, existing.OrgID, existing.ProjectID, ownerID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have write access to this API key", "forbidden")
		return
	}

	var req updateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	updated := &domainAPIKey.APIKey{
		ID: id, Name: req.Name, MonthlyBudgetUSD: req.MonthlyBudgetUSD,
		ProjectID: req.ProjectID, AppID: req.ApplicationID,
		RPMLimit: req.RPMLimit, TPMLimit: req.TPMLimit,
		MaxConcurrency: req.MaxConcurrency,
		AllowedModels:  req.AllowedModels, DeniedModels: req.DeniedModels,
	}
	if err := h.repo.Update(r.Context(), updated); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "update_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, updated)
}
