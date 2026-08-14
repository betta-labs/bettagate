package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	domainModel "github.com/betta-labs/bettagate/internal/domain/model"
	domainProvider "github.com/betta-labs/bettagate/internal/domain/provider"
	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	gatewayProvider "github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/betta-labs/bettagate/internal/routing"
	"github.com/go-chi/chi/v5"
)

type ProviderHandler struct {
	repo        *postgres.ProviderRepository
	routingRepo *postgres.RoutingRepository
	modelRepo   *postgres.ModelRepository
	resolver    routing.Resolver
	invalidate  func(providerID string) // drops the cached Provider instance, if wired
	validate    func(pType gatewayProvider.ProviderType, cfg gatewayProvider.Config) error
}

func NewProviderHandler(repo *postgres.ProviderRepository, invalidators ...func(providerID string)) *ProviderHandler {
	h := &ProviderHandler{repo: repo}
	if len(invalidators) > 0 {
		h.invalidate = invalidators[0]
	}
	return h
}

func (h *ProviderHandler) SetAutoRouting(routingRepo *postgres.RoutingRepository, modelRepo *postgres.ModelRepository, resolver routing.Resolver) {
	h.routingRepo = routingRepo
	h.modelRepo = modelRepo
	h.resolver = resolver
}

// SetValidator registers a config-validation hook (dry-run factory) so
// provider create/update fails fast instead of on the first request.
func (h *ProviderHandler) SetValidator(fn func(pType gatewayProvider.ProviderType, cfg gatewayProvider.Config) error) {
	h.validate = fn
}

type createProviderRequest struct {
	OrgID          string                      `json:"organization_id"`
	Name           string                      `json:"name"`
	Type           domainProvider.ProviderType `json:"type"`
	BaseURL        string                      `json:"base_url"`
	APIKey         string                      `json:"api_key"`
	SelectedModels []string                    `json:"selected_models,omitempty"`
	Metadata       map[string]any              `json:"metadata,omitempty"`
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
		OrgID:    req.OrgID,
		Name:     req.Name,
		Type:     req.Type,
		BaseURL:  req.BaseURL,
		Status:   "active",
		Metadata: req.Metadata,
	}

	if h.validate != nil {
		if err := h.validate(gatewayProvider.ProviderType(req.Type), gatewayProvider.Config{
			BaseURL: req.BaseURL, APIKey: req.APIKey, Metadata: req.Metadata,
		}); err != nil {
			normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error",
				err.Error(), "invalid_provider_config")
			return
		}
	}

	if err := h.repo.Create(r.Context(), p); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "create_failed")
		return
	}

	if err := h.repo.SaveCredential(r.Context(), p.ID, req.APIKey); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error",
			fmt.Sprintf("failed to encrypt and save provider credential: %v", err), "credential_failed")
		return
	}
	p.HasAPIKey = true

	// Auto-create models & 1:1 default routing rules for selected models
	if len(req.SelectedModels) > 0 {
		for _, mID := range req.SelectedModels {
			mID = strings.TrimSpace(mID)
			if mID == "" {
				continue
			}
			if h.modelRepo != nil {
				_ = h.modelRepo.Create(r.Context(), &domainModel.Model{
					OrgID:           p.OrgID,
					ProviderID:      p.ID,
					ProviderModelID: mID,
					DisplayName:     mID,
					Capabilities:    []string{"chat"},
					Status:          "active",
				})
			}
			if h.routingRepo != nil {
				ruleName := mID
				rule := &domainRouting.Rule{
					OrgID:      p.OrgID,
					Name:       &ruleName,
					MatchModel: mID,
					Strategy:   domainRouting.StrategyExplicit,
					Status:     "active",
					Targets: []domainRouting.Target{
						{ProviderID: p.ID, ModelID: mID, Priority: 1, Weight: 100},
					},
				}
				_ = h.routingRepo.Create(r.Context(), rule)
				if h.resolver != nil {
					h.resolver.RegisterRule(rule, routing.BuildRouteTargets(rule.Targets))
				}
			}
		}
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

// ListTemplates returns the shipped provider catalog (type, default base URL,
// suggested models, credential hints).
func (h *ProviderHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": gatewayProvider.ProviderTemplates})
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

	if h.invalidate != nil {
		h.invalidate(id)
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted", "id": id})
}

type updateProviderRequest struct {
	Name     string         `json:"name"`
	BaseURL  string         `json:"base_url"`
	Status   string         `json:"status"`
	APIKey   string         `json:"api_key,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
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
	if req.Metadata != nil {
		existing.Metadata = req.Metadata
	}

	if (req.BaseURL != "" || req.APIKey != "" || req.Metadata != nil) && h.validate != nil {
		cfg := gatewayProvider.Config{BaseURL: existing.BaseURL, Metadata: existing.Metadata}
		if req.APIKey != "" {
			cfg.APIKey = req.APIKey
		} else if key, keyErr := h.repo.GetDecryptedAPIKey(r.Context(), id); keyErr == nil {
			cfg.APIKey = key
		}
		if err := h.validate(gatewayProvider.ProviderType(existing.Type), cfg); err != nil {
			normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error",
				err.Error(), "invalid_provider_config")
			return
		}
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
		existing.HasAPIKey = true
	}

	if h.invalidate != nil {
		h.invalidate(id)
	}

	normalize.WriteJSON(w, http.StatusOK, existing)
}
