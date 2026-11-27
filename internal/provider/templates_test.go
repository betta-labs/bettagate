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
		{modelID: "gpt-6.2-astra", wantFound: true, wantInput: 8.00},
		{modelID: "gpt-6.2-sol", wantFound: true, wantInput: 2.00},
		{modelID: "gpt-6-luna", wantFound: true, wantInput: 0.10},
		{modelID: "claude-fable-5.2", wantFound: true, wantInput: 8.00},
		{modelID: "claude-sonnet-5.5", wantFound: true, wantInput: 2.00},
		{modelID: "gemini-4-argon", wantFound: true, wantInput: 2.00},
		{modelID: "gemini-4-hydrogen", wantFound: true, wantInput: 1.50},
		{modelID: "deepseek-flash", wantFound: true, wantInput: 0.30},
		{modelID: "deepseek-v4-pro", wantFound: true, wantInput: 1.32},
		{modelID: "kimi-k3.1-pro", wantFound: true, wantInput: 2.00},
		{modelID: "glm-5.3", wantFound: true, wantInput: 1.40},
		{modelID: "qwen4-max", wantFound: true, wantInput: 1.50},
		{modelID: "Doubao-Seed-2.1-pro", wantFound: true, wantInput: 0.85},
		{modelID: "grok-4.7", wantFound: true, wantInput: 2.00},
		{modelID: "mistral-large-4", wantFound: true, wantInput: 0.70},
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
	for _, id := range []string{"deepseek-chat", "deepseek-reasoner", "gpt-4.1", "gpt-4o"} {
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
