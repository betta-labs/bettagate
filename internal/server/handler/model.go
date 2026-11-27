package handler

import (
	"encoding/json"
	"net/http"

	domainModel "github.com/betta-labs/bettagate/internal/domain/model"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type ModelHandler struct {
	repo *postgres.ModelRepository
}

func NewModelHandler(repo *postgres.ModelRepository) *ModelHandler {
	return &ModelHandler{repo: repo}
}

type createModelRequest struct {
	OrgID           string   `json:"organization_id"`
	ProviderID      string   `json:"provider_id"`
	ProviderModelID string   `json:"provider_model_id"`
	DisplayName     string   `json:"display_name"`
	ContextWindow   *int     `json:"context_window,omitempty"`
	Capabilities    []string `json:"capabilities"`
	InputPrice      *float64 `json:"input_price,omitempty"`
	OutputPrice     *float64 `json:"output_price,omitempty"`
}

func (h *ModelHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	if req.OrgID == "" {
		req.OrgID = "*"
	}
	if req.ProviderID == "" || req.ProviderModelID == "" || req.DisplayName == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "provider_id, provider_model_id and display_name are required", "missing_parameters")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, req.OrgID)
	if !ok {
		return
	}
	req.OrgID = orgID

	if h.repo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "model repository unavailable", "unavailable")
		return
	}

	m := &domainModel.Model{
		OrgID:           req.OrgID,
		ProviderID:      req.ProviderID,
		ProviderModelID: req.ProviderModelID,
		DisplayName:     req.DisplayName,
		ContextWindow:   req.ContextWindow,
		Capabilities:    req.Capabilities,
		InputPrice:      req.InputPrice,
		OutputPrice:     req.OutputPrice,
		Currency:        "USD",
		Status:          "active",
	}

	if err := h.repo.Create(r.Context(), m); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusCreated, m)
}

func (h *ModelHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainModel.Model{}})
		return
	}
	models, err := h.repo.ListAll(r.Context())
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if models == nil {
		models = []*domainModel.Model{}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": models})
}

func (h *ModelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "id is required", "missing_id")
		return
	}
	if h.repo == nil {
		if _, ok := resolveWritableOrg(w, r, ""); !ok {
			return
		}
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "model repository unavailable", "unavailable")
		return
	}
	if m, err := h.repo.GetByID(r.Context(), id); err == nil && m != nil {
		if !gwMiddleware.OrgCanWrite(r.Context(), m.OrgID) {
			normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "org admin role required for this operation", "forbidden")
			return
		}
	} else if _, ok := resolveWritableOrg(w, r, ""); !ok {
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "delete_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}
