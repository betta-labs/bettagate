package provider

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Config is the structured input used to construct a provider client. It
// carries the persisted provider row (id/name/base_url), the decrypted
// credential, and free-form metadata that adapters interpret for
// provider-specific settings (region, api_version, headers, ...).
type Config struct {
	ID       string
	Name     string
	BaseURL  string
	APIKey   string
	Metadata map[string]any
}

// Standard metadata keys recognized by provider adapters.
const (
	MetadataRegion        = "region"         // Bedrock / VertexAI region
	MetadataProject       = "project"        // VertexAI GCP project override
	MetadataAPIVersion    = "api_version"    // Azure OpenAI api-version
	MetadataHeaders       = "headers"        // extra per-request headers (map[string]string)
	MetadataOutboundProxy = "outbound_proxy" // per-provider outbound HTTP/HTTPS/SOCKS5 proxy URL
)

// MetadataString returns the string value for key, or "" when absent.
func (c Config) MetadataString(key string) string {
	if c.Metadata == nil {
		return ""
	}
	if v, ok := c.Metadata[key].(string); ok {
		return v
	}
	return ""
}

// DefaultBaseURL returns the shipped default base URL for a provider type,
// or "" when the type has no template entry.
func DefaultBaseURL(t ProviderType) string {
	if tmpl := TemplateForType(t); tmpl != nil {
		return tmpl.DefaultBaseURL
	}
	return ""
}

// Factory defines an interface for instantiating Provider clients.
// Concrete implementations live in internal/app to avoid import cycles
// (sub-packages openai/anthropic/gemini all import this package).
type Factory interface {
	CreateProvider(providerType ProviderType, cfg Config) (Provider, error)
}

// ConstructorFunc is a function signature for provider constructors registered
// by sub-packages at init time. Constructors must validate the config and
// return an error so misconfiguration surfaces at lookup/create time rather
// than on the first request.
type ConstructorFunc func(cfg Config, httpClient *http.Client) (Provider, error)

var constructorRegistry = map[ProviderType]ConstructorFunc{}

// RegisterConstructor allows sub-packages to register their constructors
// without creating circular import dependencies.
func RegisterConstructor(t ProviderType, fn ConstructorFunc) {
	constructorRegistry[t] = fn
}

type DefaultFactory struct {
	httpClient *http.Client
}

func NewDefaultFactory(httpClient *http.Client) *DefaultFactory {
	if httpClient == nil {
		httpClient = GetSharedHTTPClient()
	}
	return &DefaultFactory{httpClient: httpClient}
}

type typedProvider struct {
	Provider
	pType ProviderType
}

func (p *typedProvider) Type() ProviderType {
	return p.pType
}

func (p *typedProvider) Capabilities() Capabilities {
	return p.Provider.Capabilities()
}

func (p *typedProvider) Rerank(ctx context.Context, req *RerankRequest) (*RerankResponse, error) {
	return p.Provider.Rerank(ctx, req)
}

// CreateProvider instantiates the correct Provider implementation for the given ProviderType.
// When an unregistered custom ProviderType is requested (e.g. "groq", "together", "siliconflow"),
// it automatically falls back to ProviderTypeCompatible (OpenAI wire format).
func (f *DefaultFactory) CreateProvider(pType ProviderType, cfg Config) (Provider, error) {
	httpClient := f.httpClient
	if proxyURL := cfg.MetadataString(MetadataOutboundProxy); proxyURL != "" {
		proxied, err := ParseAndBuildHTTPClient(proxyURL, 300*time.Second)
		if err != nil {
			return nil, fmt.Errorf("provider %q outbound proxy: %w", cfg.Name, err)
		}
		httpClient = proxied
	}

	fn, ok := constructorRegistry[pType]
	if !ok {
		// Decoupled fallback: any unregistered OpenAI-compatible custom vendor type
		// falls back to the registered compatible/openai constructor.
		fn, ok = constructorRegistry[ProviderTypeCompatible]
		if !ok {
			return nil, fmt.Errorf("provider: unsupported provider type: %q (fallback compatible provider not registered)", pType)
		}
		p, err := fn(cfg, httpClient)
		if err != nil {
			return nil, err
		}
		return &typedProvider{Provider: p, pType: pType}, nil
	}
	return fn(cfg, httpClient)
}
