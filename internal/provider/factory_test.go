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

func TestFactory_PerProviderOutboundProxy(t *testing.T) {
	factory := provider.NewDefaultFactory(nil)

	for _, proxyURL := range []string{
		"http://user:pass@127.0.0.1:8080",
		"socks5://127.0.0.1:1080",
		"socks5h://proxy-user:secret@127.0.0.1:1080",
	} {
		p, err := factory.CreateProvider(provider.ProviderTypeOpenAI, provider.Config{
			ID:      "prov-proxy",
			Name:    "Proxied OpenAI",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-test",
			Metadata: map[string]any{
				provider.MetadataOutboundProxy: proxyURL,
			},
		})
		if err != nil {
			t.Fatalf("expected valid outbound proxy %q to succeed, got %v", proxyURL, err)
		}
		if p == nil {
			t.Fatalf("expected non-nil provider for proxy %q", proxyURL)
		}
	}

	// Invalid scheme fails fast
	if _, err := factory.CreateProvider(provider.ProviderTypeOpenAI, provider.Config{
		ID:      "prov-bad-proxy",
		Name:    "Bad Proxy",
		BaseURL: "https://api.openai.com/v1",
		APIKey:  "sk-test",
		Metadata: map[string]any{
			provider.MetadataOutboundProxy: "ftp://127.0.0.1:21",
		},
	}); err == nil {
		t.Fatal("expected unsupported proxy scheme to return error")
	}

	// MaskProxyURL hides password without breaking host/user visibility
	masked := provider.MaskProxyURL("http://alice:s3cr3t@proxy.corp.local:3128")
	if masked != "http://alice:***@proxy.corp.local:3128" {
		t.Errorf("unexpected masked proxy URL: %q", masked)
	}
}
