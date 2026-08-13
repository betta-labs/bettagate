package handler

import (
	"encoding/json"
	"net/http"

	domainModelPrice "github.com/betta-labs/bettagate/internal/domain/modelprice"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	gatewayProvider "github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type ModelPriceHandler struct {
	repo *postgres.ModelPriceRepository
}

func NewModelPriceHandler(repo *postgres.ModelPriceRepository) *ModelPriceHandler {
	return &ModelPriceHandler{repo: repo}
}

type upsertModelPriceRequest struct {
	OrgID        string  `json:"organization_id"`
	ModelID      string  `json:"model_id"`
	ProviderType string  `json:"provider_type,omitempty"`
	InputPrice   float64 `json:"input_price"`
	OutputPrice  float64 `json:"output_price"`
}

// List returns custom model price overrides joined with shipped catalog default templates.
func (h *ModelPriceHandler) List(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" {
		orgID = defaultOrgID
	}

	var overrides []*domainModelPrice.ModelPrice
	var err error
	if h.repo != nil {
		overrides, err = h.repo.ListByOrg(r.Context(), orgID)
		if err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
			return
		}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"data":      overrides,
		"templates": gatewayProvider.ProviderTemplates,
	})
}

// Upsert creates or updates a custom price override for a model.
func (h *ModelPriceHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "modelprice repository unavailable", "unavailable")
		return
	}

	var req upsertModelPriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.ModelID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model_id is required", "missing_parameters")
		return
	}

	if req.OrgID == "" {
		req.OrgID = defaultOrgID
	}
	orgID, ok := resolveWritableOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID

	userID := gwMiddleware.AdminUserIDFromContext(r.Context())
	updatedBy := "system"
	if userID != "" {
		updatedBy = userID
	}

	mp := &domainModelPrice.ModelPrice{
		OrgID:        req.OrgID,
		ModelID:      req.ModelID,
		ProviderType: req.ProviderType,
		InputPrice:   req.InputPrice,
		OutputPrice:  req.OutputPrice,
		UpdatedBy:    updatedBy,
	}

	out, err := h.repo.Upsert(r.Context(), mp)
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "upsert_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, out)
}

// Delete removes a custom price override for a model.
func (h *ModelPriceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "modelprice repository unavailable", "unavailable")
		return
	}

	modelID := chi.URLParam(r, "model_id")
	if modelID == "" {
		modelID = r.URL.Query().Get("model_id")
	}
	if modelID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model_id is required", "missing_parameters")
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	if orgID != "" && orgID != "*" {
		if !gwMiddleware.OrgCanWrite(r.Context(), orgID) {
			normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have write access to this organization", "forbidden")
			return
		}
	}

	if err := h.repo.Delete(r.Context(), orgID, modelID); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "delete_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "model_id": modelID})
}
