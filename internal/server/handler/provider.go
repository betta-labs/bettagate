package handler

import (
	"context"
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
	lookup      func(providerID string) (gatewayProvider.Provider, error)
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

// SetProviderLookup wires a live provider lookup function for upstream model discovery.
func (h *ProviderHandler) SetProviderLookup(fn func(providerID string) (gatewayProvider.Provider, error)) {
	h.lookup = fn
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

	normalize.WriteJSON(w, http.StatusCreated, sanitizeProviderForResponse(p))
}

func sanitizeProviderForResponse(p *domainProvider.Provider) *domainProvider.Provider {
	if p == nil {
		return nil
	}
	clone := *p
	if p.Metadata != nil {
		metaCopy := make(map[string]any, len(p.Metadata))
		for k, v := range p.Metadata {
			if k == gatewayProvider.MetadataOutboundProxy {
				if raw, ok := v.(string); ok && raw != "" {
					metaCopy[k] = gatewayProvider.MaskProxyURL(raw)
					continue
				}
			}
			metaCopy[k] = v
		}
		clone.Metadata = metaCopy
	}
	return &clone
}

func sanitizeProvidersForResponse(list []*domainProvider.Provider) []*domainProvider.Provider {
	out := make([]*domainProvider.Provider, 0, len(list))
	for _, p := range list {
		out = append(out, sanitizeProviderForResponse(p))
	}
	return out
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
		"data": sanitizeProvidersForResponse(providers),
	})
}

// ListTemplates returns the active provider catalog (shipped baseline merged
// with any external BG_MODEL_CATALOG_PATH overrides).
func (h *ProviderHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": gatewayProvider.GetCatalogTemplates()})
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
		// Preserve embedded proxy credentials if the client submitted back the masked string unchanged.
		if incomingProxy, ok := req.Metadata[gatewayProvider.MetadataOutboundProxy].(string); ok && existing.Metadata != nil {
			if existingProxy, ok2 := existing.Metadata[gatewayProvider.MetadataOutboundProxy].(string); ok2 && existingProxy != "" {
				if incomingProxy == gatewayProvider.MaskProxyURL(existingProxy) {
					req.Metadata[gatewayProvider.MetadataOutboundProxy] = existingProxy
				}
			}
		}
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

	normalize.WriteJSON(w, http.StatusOK, sanitizeProviderForResponse(existing))
}

func (h *ProviderHandler) registeredModelSet(ctx context.Context, providerID string) map[string]bool {
	registered := make(map[string]bool)
	if h.modelRepo == nil {
		return registered
	}
	models, err := h.modelRepo.ListAll(ctx)
	if err != nil {
		return registered
	}
	for _, m := range models {
		if m != nil && m.ProviderID == providerID {
			registered[m.ProviderModelID] = true
		}
	}
	return registered
}

func (h *ProviderHandler) discoverForProvider(ctx context.Context, existing *domainProvider.Provider) (models []gatewayProvider.DiscoveredModel, source string, warn string) {
	registered := h.registeredModelSet(ctx, existing.ID)

	if h.lookup != nil {
		if prov, lerr := h.lookup(existing.ID); lerr == nil && prov != nil {
			if disc, ok := prov.(gatewayProvider.ModelDiscoveryProvider); ok {
				live, derr := disc.ListModels(ctx)
				if derr == nil {
					source = "upstream"
					models = live
				} else {
					warn = derr.Error()
				}
			}
		} else if lerr != nil {
			warn = lerr.Error()
		}
	}

	if source == "" {
		source = "catalog_fallback"
		tmpl := gatewayProvider.TemplateForType(gatewayProvider.ProviderType(existing.Type))
		if tmpl != nil {
			for _, m := range tmpl.Models {
				if m.Deprecated {
					continue
				}
				models = append(models, gatewayProvider.DiscoveredModel{
					ID:            m.ModelID,
					DisplayName:   m.DisplayName,
					ContextWindow: m.ContextWindow,
					InputPrice:    m.DefaultInputPrice,
					OutputPrice:   m.DefaultOutputPrice,
				})
			}
		}
	}

	for i := range models {
		if meta, ok := gatewayProvider.LookupDynamicModelMetadata(models[i].ID); ok {
			if models[i].DisplayName == "" {
				models[i].DisplayName = meta.DisplayName
			}
			if models[i].ContextWindow == 0 {
				models[i].ContextWindow = meta.ContextWindow
			}
			if models[i].InputPrice == 0 {
				models[i].InputPrice = meta.DefaultInputPrice
			}
			if models[i].OutputPrice == 0 {
				models[i].OutputPrice = meta.DefaultOutputPrice
			}
		}
		if models[i].DisplayName == "" {
			models[i].DisplayName = models[i].ID
		}
		models[i].AlreadyRegistered = registered[models[i].ID]
	}

	return models, source, warn
}

// DiscoverModels queries the upstream provider's live model catalog (when supported)
// and falls back to the dynamic template catalog if the adapter does not expose /models.
func (h *ProviderHandler) DiscoverModels(w http.ResponseWriter, r *http.Request) {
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
	if !gwMiddleware.OrgAllowed(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have access to this organization", "forbidden")
		return
	}

	models, source, warn := h.discoverForProvider(r.Context(), existing)
	if models == nil {
		models = []gatewayProvider.DiscoveredModel{}
	}
	res := map[string]any{
		"source": source,
		"data":   models,
	}
	if warn != "" {
		res["warning"] = warn
	}
	normalize.WriteJSON(w, http.StatusOK, res)
}

type syncModelsRequest struct {
	Models    []string `json:"models,omitempty"`
	AutoRoute *bool    `json:"auto_route,omitempty"`
}

// SyncModels imports discovered (or explicitly listed) models for a provider into
// the Model Registry and optionally creates 1:1 default routing rules.
func (h *ProviderHandler) SyncModels(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "provider id is required", "missing_id")
		return
	}
	if h.repo == nil || h.modelRepo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "provider or model repository unavailable", "unavailable")
		return
	}
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "provider not found", "not_found")
		return
	}
	if !gwMiddleware.OrgCanWrite(r.Context(), existing.OrgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "you do not have write access to this organization", "forbidden")
		return
	}

	var req syncModelsRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	autoRoute := true
	if req.AutoRoute != nil {
		autoRoute = *req.AutoRoute
	}

	discovered, source, warn := h.discoverForProvider(r.Context(), existing)
	discoveredMap := make(map[string]gatewayProvider.DiscoveredModel, len(discovered))
	for _, m := range discovered {
		discoveredMap[m.ID] = m
	}

	targetIDs := req.Models
	if len(targetIDs) == 0 {
		for _, m := range discovered {
			if !m.AlreadyRegistered {
				targetIDs = append(targetIDs, m.ID)
			}
		}
	}

	registered := h.registeredModelSet(r.Context(), existing.ID)
	imported := make([]string, 0)
	skipped := make([]string, 0)

	for _, rawID := range targetIDs {
		mID := strings.TrimSpace(rawID)
		if mID == "" {
			continue
		}
		if registered[mID] {
			skipped = append(skipped, mID)
			continue
		}

		displayName := mID
		var ctxWin *int
		var inPrice, outPrice *float64
		caps := []string{"chat"}

		if dm, ok := discoveredMap[mID]; ok {
			if dm.DisplayName != "" {
				displayName = dm.DisplayName
			}
			if dm.ContextWindow > 0 {
				wVal := dm.ContextWindow
				ctxWin = &wVal
			}
			if dm.InputPrice > 0 || dm.OutputPrice > 0 {
				ip, op := dm.InputPrice, dm.OutputPrice
				inPrice, outPrice = &ip, &op
			}
		}
		if meta, ok := gatewayProvider.LookupDynamicModelMetadata(mID); ok {
			if displayName == mID && meta.DisplayName != "" {
				displayName = meta.DisplayName
			}
			if ctxWin == nil && meta.ContextWindow > 0 {
				wVal := meta.ContextWindow
				ctxWin = &wVal
			}
			if inPrice == nil && (meta.DefaultInputPrice > 0 || meta.DefaultOutputPrice > 0) {
				ip, op := meta.DefaultInputPrice, meta.DefaultOutputPrice
				inPrice, outPrice = &ip, &op
			}
			if meta.SupportsVision {
				caps = append(caps, "vision")
			}
			if meta.SupportsTools {
				caps = append(caps, "tools")
			}
			if meta.SupportsReason {
				caps = append(caps, "reasoning")
			}
		}

		if cErr := h.modelRepo.Create(r.Context(), &domainModel.Model{
			OrgID:           existing.OrgID,
			ProviderID:      existing.ID,
			ProviderModelID: mID,
			DisplayName:     displayName,
			ContextWindow:   ctxWin,
			Capabilities:    caps,
			InputPrice:      inPrice,
			OutputPrice:     outPrice,
			Currency:        "USD",
			Status:          "active",
		}); cErr != nil {
			skipped = append(skipped, mID)
			continue
		}
		registered[mID] = true
		imported = append(imported, mID)

		if autoRoute && h.routingRepo != nil {
			ruleName := mID
			rule := &domainRouting.Rule{
				OrgID:      existing.OrgID,
				Name:       &ruleName,
				MatchModel: mID,
				Strategy:   domainRouting.StrategyExplicit,
				Status:     "active",
				Targets: []domainRouting.Target{
					{ProviderID: existing.ID, ModelID: mID, Priority: 1, Weight: 100},
				},
			}
			_ = h.routingRepo.Create(r.Context(), rule)
			if h.resolver != nil {
				h.resolver.RegisterRule(rule, routing.BuildRouteTargets(rule.Targets))
			}
		}
	}

	out := map[string]any{
		"source":   source,
		"imported": imported,
		"skipped":  skipped,
	}
	if warn != "" {
		out["warning"] = warn
	}
	normalize.WriteJSON(w, http.StatusOK, out)
}
