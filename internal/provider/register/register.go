package register

// Package register wires provider sub-package constructors into the
// provider.DefaultFactory registry, breaking the import cycle between
// the provider package and its sub-packages.
//
// Import this package exactly once in internal/app/app.go using a blank import:
//
//	import _ "github.com/betta-labs/bettagate/internal/provider/register"

import (
	"net/http"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/anthropic"
	"github.com/betta-labs/bettagate/internal/provider/gemini"
	"github.com/betta-labs/bettagate/internal/provider/openai"
)

func init() {
	provider.RegisterConstructor(provider.ProviderTypeOpenAI,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return openai.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeCompatible,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return openai.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeAnthropic,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return anthropic.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeGemini,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return gemini.NewClient(id, name, baseURL, apiKey, httpClient)
		})
}
