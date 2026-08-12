package provider

import (
	"fmt"
	"net/http"
)

// Factory defines an interface for instantiating Provider clients.
// Concrete implementations live in internal/app to avoid import cycles
// (sub-packages openai/anthropic/gemini all import this package).
type Factory interface {
	CreateProvider(id, name string, providerType ProviderType, baseURL, apiKey string) (Provider, error)
}

// ConstructorFunc is a function signature for provider constructors registered
// by sub-packages at init time.
type ConstructorFunc func(id, name, baseURL, apiKey string, httpClient *http.Client) Provider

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

// CreateProvider instantiates the correct Provider implementation for the given ProviderType.
func (f *DefaultFactory) CreateProvider(id, name string, pType ProviderType, baseURL, apiKey string) (Provider, error) {
	fn, ok := constructorRegistry[pType]
	if !ok {
		return nil, fmt.Errorf("provider: unsupported provider type: %q (not registered)", pType)
	}
	return fn(id, name, baseURL, apiKey, f.httpClient), nil
}
