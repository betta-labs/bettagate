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
	"github.com/betta-labs/bettagate/internal/provider/azure"
	"github.com/betta-labs/bettagate/internal/provider/bailian"
	"github.com/betta-labs/bettagate/internal/provider/bedrock"
	"github.com/betta-labs/bettagate/internal/provider/deepseek"
	"github.com/betta-labs/bettagate/internal/provider/gemini"
	"github.com/betta-labs/bettagate/internal/provider/openai"
	"github.com/betta-labs/bettagate/internal/provider/qianfan"
	"github.com/betta-labs/bettagate/internal/provider/volcengine"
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

	provider.RegisterConstructor(provider.ProviderTypeDeepSeek,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return deepseek.NewClient(id, name, baseURL, apiKey)
		})

	provider.RegisterConstructor(provider.ProviderTypeKimi,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://api.moonshot.cn/v1"
			}
			return openai.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeZhipu,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://open.bigmodel.cn/api/paas/v4/"
			}
			return openai.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeQwen,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
			}
			return openai.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeAzure,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return azure.NewClient(id, name, baseURL, apiKey)
		})

	provider.RegisterConstructor(provider.ProviderTypeBedrock,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return bedrock.NewClient(id, name, baseURL, apiKey)
		})

	provider.RegisterConstructor(provider.ProviderTypeQianfan,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return qianfan.NewClient(id, name, baseURL, apiKey)
		})

	provider.RegisterConstructor(provider.ProviderTypeBailian,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return bailian.NewClient(id, name, baseURL, apiKey)
		})

	provider.RegisterConstructor(provider.ProviderTypeVolcengine,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return volcengine.NewClient(id, name, baseURL, apiKey)
		})
}
