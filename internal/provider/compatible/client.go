// Package compatible provides an OpenAI-compatible passthrough provider adapter.
// It reuses the full OpenAI client implementation, only replacing the base URL.
// This covers DeepSeek, Moonshot, SiliconFlow, Together AI, and any service
// that speaks the OpenAI Chat Completions API format.
package compatible

import (
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/openai"
	"net/http"
)

// NewClient creates an OpenAI-compatible provider client pointing at a custom base URL.
// The provider type is reported as ProviderTypeCompatible for routing and audit purposes.
func NewClient(id, name, baseURL, apiKey string, httpClient *http.Client) *openai.Client {
	if httpClient == nil {
		httpClient = provider.GetSharedHTTPClient()
	}
	// Reuse the battle-tested OpenAI client with a custom base URL.
	// The transformer handles request/response normalization identically.
	return openai.NewClient(id, name, baseURL, apiKey, httpClient)
}
