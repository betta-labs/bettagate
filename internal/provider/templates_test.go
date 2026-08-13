package provider_test

import (
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestProviderTemplates_CatalogCompleteness(t *testing.T) {
	if len(provider.ProviderTemplates) == 0 {
		t.Fatal("expected ProviderTemplates to contain shipped catalog entries")
	}

	for _, tmpl := range provider.ProviderTemplates {
		if tmpl.Type == "" {
			t.Errorf("template %s has empty Type", tmpl.Name)
		}
		if tmpl.Name == "" {
			t.Errorf("template %v has empty Name", tmpl.Type)
		}
		if tmpl.DefaultBaseURL == "" {
			t.Errorf("template %s has empty DefaultBaseURL", tmpl.Name)
		}

		// Verify model template details if present
		for _, m := range tmpl.Models {
			if m.ModelID == "" {
				t.Errorf("template %s contains model with empty ModelID", tmpl.Name)
			}
			if m.DefaultInputPrice < 0 || m.DefaultOutputPrice < 0 {
				t.Errorf("model %s has negative default price", m.ModelID)
			}
		}
	}
}

func TestLookupModelDefaultPrice(t *testing.T) {
	tests := []struct {
		modelID   string
		wantFound bool
		wantInput float64
	}{
		{modelID: "deepseek-v4-flash", wantFound: true, wantInput: 0.14},
		{modelID: "deepseek-v4-pro", wantFound: true, wantInput: 0.435},
		{modelID: "gpt-5.5", wantFound: true, wantInput: 47.50},
		{modelID: "gpt-4.1", wantFound: true, wantInput: 2.00},
		{modelID: "claude-fable-5", wantFound: true, wantInput: 100.00},
		{modelID: "claude-sonnet-5", wantFound: true, wantInput: 20.00},
		{modelID: "gemini-3.5-flash", wantFound: true, wantInput: 14.25},
		{modelID: "kimi-k3", wantFound: true, wantInput: 3.00},
		{modelID: "zai-org/glm-5.2", wantFound: true, wantInput: 14.00},
		{modelID: "qwen3.7-max", wantFound: true, wantInput: 2.80},
		{modelID: "minimax/minimax-m3", wantFound: true, wantInput: 3.00},
		{modelID: "grok-4-fast-reasoning", wantFound: true, wantInput: 1.90},
		{modelID: "non-existent-model-xyz", wantFound: false, wantInput: 0.0},
		{modelID: "", wantFound: false, wantInput: 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.modelID, func(t *testing.T) {
			inp, _, found := provider.LookupModelDefaultPrice(tt.modelID)
			if found != tt.wantFound {
				t.Errorf("LookupModelDefaultPrice(%q) found = %v, want %v", tt.modelID, found, tt.wantFound)
			}
			if found && inp != tt.wantInput {
				t.Errorf("LookupModelDefaultPrice(%q) inputPrice = %v, want %v", tt.modelID, inp, tt.wantInput)
			}
		})
	}
}

func TestProviderTemplates_DeprecatedModelsStillPriceable(t *testing.T) {
	// Legacy model IDs that are still routable by existing deployments must
	// keep catalog defaults so usage/cost estimation stays honest.
	for _, id := range []string{"deepseek-chat", "deepseek-reasoner", "moonshot-v1-8k", "gpt-4o", "claude-3-5-sonnet-20241022"} {
		if _, _, found := provider.LookupModelDefaultPrice(id); !found {
			t.Errorf("legacy model %q lost its catalog default price", id)
		}
	}
}

func TestTemplateForType(t *testing.T) {
	tmpl := provider.TemplateForType(provider.ProviderTypeOpenAI)
	if tmpl == nil {
		t.Fatal("expected OpenAI template")
	}
	if tmpl.Name == "" {
		t.Error("expected non-empty template name")
	}
}
