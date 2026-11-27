package provider_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestCatalog_LoadExternalOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.json")

	payload := `[
		{
			"type": "custom-ai",
			"name": "Custom Dynamic Vendor",
			"default_base_url": "https://api.custom.example/v1",
			"models": [
				{
					"model_id": "custom-model-2026",
					"display_name": "Custom Model 2026",
					"context_window": 256000,
					"default_input_price": 1.25,
					"default_output_price": 5.00
				}
			]
		}
	]`
	if err := os.WriteFile(path, []byte(payload), 0644); err != nil {
		t.Fatalf("write catalog file failed: %v", err)
	}

	if err := provider.LoadCatalogFromFile(path); err != nil {
		t.Fatalf("LoadCatalogFromFile failed: %v", err)
	}

	tmpl := provider.TemplateForType("custom-ai")
	if tmpl == nil || tmpl.Name != "Custom Dynamic Vendor" {
		t.Fatalf("expected merged custom-ai template, got %+v", tmpl)
	}

	in, out, found := provider.LookupDynamicModelDefaultPrice("custom-model-2026")
	if !found || in != 1.25 || out != 5.00 {
		t.Errorf("expected dynamic price (1.25, 5.00, true), got (%v, %v, %v)", in, out, found)
	}
}
