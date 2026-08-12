package handler

import (
	"encoding/json"
	"net/http"

	"github.com/betta-labs/bettagate/internal/auth"
	domainAPIKey "github.com/betta-labs/bettagate/internal/domain/apikey"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
)

type APIKeyHandler struct {
	repo *postgres.APIKeyRepository
}

func NewAPIKeyHandler(repo *postgres.APIKeyRepository) *APIKeyHandler {
	return &APIKeyHandler{repo: repo}
}

type createAPIKeyRequest struct {
	OrgID     string  `json:"organization_id"`
	AppID     *string `json:"application_id,omitempty"`
	Name      string  `json:"name"`
	KeyPrefix string  `json:"key_prefix,omitempty"`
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
	orgID, ok := resolveAllowedOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID

	rawKey, keyHash, maskedKey, err := auth.GenerateAPIKey(req.KeyPrefix)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "failed to generate API key", "generation_failed")
		return
	}

	prefix := req.KeyPrefix
	if prefix == "" {
		prefix = auth.DefaultKeyPrefix
	}

	keyEntity := &domainAPIKey.APIKey{
		OrgID:     req.OrgID,
		AppID:     req.AppID,
		Name:      req.Name,
		KeyPrefix: prefix,
		KeyHash:   keyHash,
		MaskedKey: maskedKey,
		Status:    "active",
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

	if err := h.repo.Revoke(r.Context(), keyID); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "revoke_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"message": "API key revoked successfully",
	})
}
