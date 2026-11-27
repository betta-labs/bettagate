package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// CatalogManager separates model catalog & default pricing data from compiled
// Go adapters. It seeds from ProviderTemplates and supports loading/reloading
// external JSON overrides (e.g. BG_MODEL_CATALOG_PATH or synced vendor feeds)
// at runtime without recompiling the gateway binary.
type CatalogManager struct {
	mu        sync.RWMutex
	templates []ProviderTemplate
	prices    map[string][2]float64
	models    map[string]ModelTemplate
}

var defaultCatalog = &CatalogManager{
	prices: make(map[string][2]float64),
	models: make(map[string]ModelTemplate),
}

// init runs after all package-level variables (including ProviderTemplates in
// templates.go) have been initialized, avoiding lexical file-order hazards.
func init() {
	defaultCatalog.mu.Lock()
	defer defaultCatalog.mu.Unlock()
	defaultCatalog.replaceLocked(ProviderTemplates)
}

func (c *CatalogManager) replaceLocked(entries []ProviderTemplate) {
	copied := make([]ProviderTemplate, len(entries))
	copy(copied, entries)
	c.templates = copied
	c.prices = make(map[string][2]float64)
	c.models = make(map[string]ModelTemplate)
	for _, pt := range copied {
		for _, m := range pt.Models {
			existing, ok := c.prices[m.ModelID]
			if !ok || (existing[0] == 0 && existing[1] == 0 && (m.DefaultInputPrice > 0 || m.DefaultOutputPrice > 0)) {
				c.prices[m.ModelID] = [2]float64{m.DefaultInputPrice, m.DefaultOutputPrice}
				c.models[m.ModelID] = m
			}
		}
	}
}

// GetCatalogTemplates returns the active provider templates (with any dynamic
// external catalog overrides merged).
func GetCatalogTemplates() []ProviderTemplate {
	defaultCatalog.mu.RLock()
	defer defaultCatalog.mu.RUnlock()
	out := make([]ProviderTemplate, len(defaultCatalog.templates))
	copy(out, defaultCatalog.templates)
	return out
}

// LoadCatalogFromFile loads an external JSON catalog array ([]ProviderTemplate)
// or object {"providers": [...]}. Matching provider types replace or extend
// the baseline catalog in memory.
func LoadCatalogFromFile(path string) error {
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("provider catalog: read %q failed: %w", path, err)
	}

	var entries []ProviderTemplate
	if err := json.Unmarshal(raw, &entries); err != nil {
		var wrapper struct {
			Providers []ProviderTemplate `json:"providers"`
		}
		if err2 := json.Unmarshal(raw, &wrapper); err2 != nil || len(wrapper.Providers) == 0 {
			return fmt.Errorf("provider catalog: invalid JSON in %q: %w", path, err)
		}
		entries = wrapper.Providers
	}

	MergeCatalogTemplates(entries)
	return nil
}

// MergeCatalogTemplates merges dynamic ProviderTemplate entries into the active
// catalog, updating prices and model metadata for matching provider types.
func MergeCatalogTemplates(entries []ProviderTemplate) {
	if len(entries) == 0 {
		return
	}
	defaultCatalog.mu.Lock()
	defer defaultCatalog.mu.Unlock()

	byType := make(map[ProviderType]int, len(defaultCatalog.templates))
	for i, pt := range defaultCatalog.templates {
		byType[pt.Type] = i
	}
	merged := make([]ProviderTemplate, len(defaultCatalog.templates))
	copy(merged, defaultCatalog.templates)

	for _, incoming := range entries {
		if idx, ok := byType[incoming.Type]; ok {
			merged[idx] = incoming
		} else {
			byType[incoming.Type] = len(merged)
			merged = append(merged, incoming)
		}
	}
	defaultCatalog.replaceLocked(merged)
}

// LookupDynamicModelDefaultPrice looks up the default input/output pricing from
// the active dynamic catalog (including any external overrides).
func LookupDynamicModelDefaultPrice(modelID string) (inputPrice, outputPrice float64, found bool) {
	defaultCatalog.mu.RLock()
	defer defaultCatalog.mu.RUnlock()
	p, ok := defaultCatalog.prices[modelID]
	if !ok {
		return 0, 0, false
	}
	return p[0], p[1], true
}

// LookupDynamicModelMetadata looks up rich metadata (display name, context
// window, default prices) for a model from the active catalog.
func LookupDynamicModelMetadata(modelID string) (ModelTemplate, bool) {
	defaultCatalog.mu.RLock()
	defer defaultCatalog.mu.RUnlock()
	m, ok := defaultCatalog.models[modelID]
	return m, ok
}
