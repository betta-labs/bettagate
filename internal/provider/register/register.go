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
	"github.com/betta-labs/bettagate/internal/provider/vertexai"
	"github.com/betta-labs/bettagate/internal/provider/volcengine"
)

func init() {
	provider.RegisterConstructor(provider.ProviderTypeOpenAI,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return openai.NewClient(id, name, baseURL, apiKey, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeCompatible,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeCompatible, httpClient)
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
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeKimi, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeZhipu,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://open.bigmodel.cn/api/paas/v4/"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeZhipu, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeQwen,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeQwen, httpClient)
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

	// --- OpenAI-compatible international & domestic (P1 expansion) ---
	provider.RegisterConstructor(provider.ProviderTypeMistral,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://api.mistral.ai/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeMistral, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeCohere,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://api.cohere.com/compatibility/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeCohere, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeOllama,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "http://localhost:11434/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeOllama, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeYi,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://api.01.ai/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeYi, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeBaichuan,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://api.baichuan-ai.com/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeBaichuan, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeHunyuan,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			if baseURL == "" {
				baseURL = "https://api.hunyuan.cloud.tencent.com/v1"
			}
			return openai.NewTypedClient(id, name, baseURL, apiKey, provider.ProviderTypeHunyuan, httpClient)
		})

	provider.RegisterConstructor(provider.ProviderTypeVertexAI,
		func(id, name, baseURL, apiKey string, httpClient *http.Client) provider.Provider {
			return vertexai.NewClient(id, name, baseURL, apiKey)
		})
}
