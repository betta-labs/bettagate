package provider_test

import (
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
	_ "github.com/betta-labs/bettagate/internal/provider/register"
)

func TestFactory_UnregisteredCustomProviderTypeFallback(t *testing.T) {
	factory := provider.NewDefaultFactory(nil)

	// Test an unregistered custom vendor type string like "groq" or "siliconflow"
	customType := provider.ProviderType("siliconflow")
	cfg := provider.Config{
		ID:      "prov-sf-1",
		Name:    "SiliconFlow",
		BaseURL: "https://api.siliconflow.cn/v1",
		APIKey:  "sf-key-123",
	}

	p, err := factory.CreateProvider(customType, cfg)
	if err != nil {
		t.Fatalf("expected CreateProvider to fall back to compatible provider for custom type %q, got error: %v", customType, err)
	}

	if p == nil {
		t.Fatal("expected non-nil provider client")
	}
	if p.ID() != "prov-sf-1" {
		t.Errorf("got ID %q, want %q", p.ID(), "prov-sf-1")
	}
	if p.Name() != "SiliconFlow" {
		t.Errorf("got Name %q, want %q", p.Name(), "SiliconFlow")
	}
	if p.Type() != customType {
		t.Errorf("got Type %q, want %q", p.Type(), customType)
	}
}
