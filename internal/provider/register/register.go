package register

// Package register wires provider sub-package constructors into the
// provider.DefaultFactory registry, breaking the import cycle between
// the provider package and its sub-packages.
//
// Import this package exactly once in internal/app/app.go using a blank import:
//
//	import _ "github.com/betta-labs/bettagate/internal/provider/register"

import (
	"fmt"
	"net/http"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/anthropic"
	"github.com/betta-labs/bettagate/internal/provider/azure"
	"github.com/betta-labs/bettagate/internal/provider/bailian"
	"github.com/betta-labs/bettagate/internal/provider/bedrock"
	"github.com/betta-labs/bettagate/internal/provider/deepseek"
	"github.com/betta-labs/bettagate/internal/provider/gemini"
	"github.com/betta-labs/bettagate/internal/provider/openai"
	"github.com/betta-labs/bettagate/internal/provider/qianfan"
	"github.com/betta-labs/bettagate/internal/provider/vertexai"
	"github.com/betta-labs/bettagate/internal/provider/volcengine"
)

func init() {
	provider.RegisterConstructor(provider.ProviderTypeOpenAI,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeOpenAI)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("openai: api_key is required")
			}
			return openai.NewClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeCompatible,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeCompatible)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("openai-compatible: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeCompatible, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeAnthropic,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeAnthropic)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("anthropic: api_key is required")
			}
			return anthropic.NewClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeGemini,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeGemini)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("gemini: api_key is required")
			}
			return gemini.NewClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeDeepSeek,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			return deepseek.NewClientWithConfig(cfg, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeKimi,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeKimi)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("kimi: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeKimi, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeZhipu,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeZhipu)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("zhipu: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeZhipu, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeQwen,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeQwen)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("qwen: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeQwen, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeAzure,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			return azure.NewClientWithConfig(cfg, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeBedrock,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			return bedrock.NewClientWithConfig(cfg, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeQianfan,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			return qianfan.NewClientWithConfig(cfg, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeBailian,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeBailian)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("bailian: api_key is required")
			}
			return bailian.NewClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeVolcengine,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeVolcengine)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("volcengine: api_key is required")
			}
			return volcengine.NewClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey), nil
		})

	// --- OpenAI-compatible international & domestic (P1 expansion) ---
	provider.RegisterConstructor(provider.ProviderTypeMistral,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeMistral)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("mistral: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeMistral, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeCohere,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeCohere)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("cohere: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeCohere, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeOllama,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeOllama)
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeOllama, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeYi,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeYi)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("yi: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeYi, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeBaichuan,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeBaichuan)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("baichuan: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeBaichuan, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeHunyuan,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			if cfg.BaseURL == "" {
				cfg.BaseURL = provider.DefaultBaseURL(provider.ProviderTypeHunyuan)
			}
			if cfg.APIKey == "" {
				return nil, fmt.Errorf("hunyuan: api_key is required")
			}
			return openai.NewTypedClient(cfg.ID, cfg.Name, cfg.BaseURL, cfg.APIKey, provider.ProviderTypeHunyuan, httpClient), nil
		})

	provider.RegisterConstructor(provider.ProviderTypeVertexAI,
		func(cfg provider.Config, httpClient *http.Client) (provider.Provider, error) {
			return vertexai.NewClientWithConfig(cfg, httpClient)
		})
}
