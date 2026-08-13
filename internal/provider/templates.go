package provider

// ModelTemplate defines metadata and default pricing for a model in the catalog.
type ModelTemplate struct {
	ModelID            string  `json:"model_id"`
	DisplayName        string  `json:"display_name"`
	ContextWindow      int     `json:"context_window"` // Maximum context window in tokens
	SupportsVision     bool    `json:"supports_vision"`
	SupportsTools      bool    `json:"supports_tools"`
	SupportsReason     bool    `json:"supports_reasoning"`
	DefaultInputPrice  float64 `json:"default_input_price"`  // Default USD per 1M prompt tokens
	DefaultOutputPrice float64 `json:"default_output_price"` // Default USD per 1M completion tokens
	Deprecated         bool    `json:"deprecated,omitempty"` // retired/deprecated upstream model
}

// ProviderTemplate is a preconfigured catalog entry: a registered adapter
// type with a default base URL, suggested models, capabilities, and setup hints.
type ProviderTemplate struct {
	Type            ProviderType `json:"type"`
	Name            string       `json:"name"`
	DefaultBaseURL  string       `json:"default_base_url"`
	Description     string       `json:"description,omitempty"`
	SuggestedModels []string     `json:"suggested_models,omitempty"`
	CredentialHint  string       `json:"credential_hint,omitempty"`

	// Capabilities
	SupportsVision bool `json:"supports_vision"`
	SupportsTools  bool `json:"supports_tools"`
	SupportsReason bool `json:"supports_reasoning"` // CoT / reasoning_content
	SupportsEmbed  bool `json:"supports_embed"`
	SupportsStream bool `json:"supports_stream"`
	SupportsImage  bool `json:"supports_image_gen"`
	SupportsAudio  bool `json:"supports_audio"`

	// Structured model catalog with pricing & context limits
	Models []ModelTemplate `json:"models,omitempty"`
}

// ProviderTemplates is the shipped provider catalog.
var ProviderTemplates = []ProviderTemplate{
	{
		Type: ProviderTypeOpenAI, Name: "OpenAI Official", DefaultBaseURL: "https://api.openai.com/v1",
		Description:     "GPT & embeddings via the official OpenAI API. gpt-4o/gpt-4o-mini/o1 为旧代际（API 仍可用），新项目优先 gpt-5 / gpt-4.1 / o3。",
		SuggestedModels: []string{"gpt-5", "gpt-5-nano", "gpt-4.1", "gpt-4.1-nano", "o3", "text-embedding-3-small"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsEmbed: true, SupportsStream: true, SupportsImage: true, SupportsAudio: true,
		Models: []ModelTemplate{
			{ModelID: "gpt-5", DisplayName: "GPT-5", ContextWindow: 400000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 10.00},
			{ModelID: "gpt-5-nano", DisplayName: "GPT-5 Nano", ContextWindow: 400000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.05, DefaultOutputPrice: 0.40},
			{ModelID: "gpt-4.1", DisplayName: "GPT-4.1", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 8.00},
			{ModelID: "gpt-4.1-nano", DisplayName: "GPT-4.1 Nano", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
			{ModelID: "o3", DisplayName: "o3 Reasoning", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 8.00},
			{ModelID: "text-embedding-3-small", DisplayName: "Text Embedding 3 Small", ContextWindow: 8191, DefaultInputPrice: 0.02, DefaultOutputPrice: 0.00},
			{ModelID: "gpt-4o", DisplayName: "GPT-4o (legacy)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 10.00, Deprecated: true},
			{ModelID: "gpt-4o-mini", DisplayName: "GPT-4o Mini (legacy)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.15, DefaultOutputPrice: 0.60, Deprecated: true},
			{ModelID: "o1", DisplayName: "o1 Reasoning (legacy)", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 15.00, DefaultOutputPrice: 60.00, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeAnthropic, Name: "Anthropic Claude", DefaultBaseURL: "https://api.anthropic.com",
		Description:     "Claude Messages API with tool use, vision and streaming tool events. claude-3-5* 已属上一代，新项目请使用 Claude 4.5/5 系列。",
		SuggestedModels: []string{"claude-sonnet-5", "claude-opus-5", "claude-haiku-4-5-20251001", "claude-fable-5"},
		CredentialHint:  "sk-ant-...",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "claude-sonnet-5", DisplayName: "Claude Sonnet 5", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00},
			{ModelID: "claude-opus-5", DisplayName: "Claude Opus 5", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 5.00, DefaultOutputPrice: 25.00},
			{ModelID: "claude-haiku-4-5-20251001", DisplayName: "Claude Haiku 4.5", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.00, DefaultOutputPrice: 5.00},
			{ModelID: "claude-fable-5", DisplayName: "Claude Fable 5", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.00, DefaultOutputPrice: 5.00},
			{ModelID: "claude-3-5-sonnet-20241022", DisplayName: "Claude 3.5 Sonnet (legacy)", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00, Deprecated: true},
			{ModelID: "claude-3-5-haiku-20241022", DisplayName: "Claude 3.5 Haiku (legacy)", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.00, DefaultOutputPrice: 5.00, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeGemini, Name: "Google Gemini", DefaultBaseURL: "https://generativelanguage.googleapis.com",
		Description:     "Gemini generateContent/embedContent via API key. gemini-1.5-pro 已弃用，优先 2.5 / 3.x 系列。",
		SuggestedModels: []string{"gemini-3.5-flash", "gemini-2.5-flash", "gemini-2.5-pro", "gemini-3.1-flash-lite", "gemini-3.1-pro-preview"},
		CredentialHint:  "AIza...",
		SupportsVision:  true, SupportsTools: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "gemini-3.5-flash", DisplayName: "Gemini 3.5 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 2.50},
			{ModelID: "gemini-3.1-flash-lite", DisplayName: "Gemini 3.1 Flash-Lite", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
			{ModelID: "gemini-3.1-pro-preview", DisplayName: "Gemini 3.1 Pro (Preview)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 15.00},
			{ModelID: "gemini-2.5-flash", DisplayName: "Gemini 2.5 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 2.50},
			{ModelID: "gemini-2.5-pro", DisplayName: "Gemini 2.5 Pro", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 10.00},
			{ModelID: "gemini-2.5-flash-lite", DisplayName: "Gemini 2.5 Flash-Lite", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
			{ModelID: "gemini-2.0-flash", DisplayName: "Gemini 2.0 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
			{ModelID: "gemini-1.5-pro", DisplayName: "Gemini 1.5 Pro (legacy)", ContextWindow: 2097152, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 5.00, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeVertexAI, Name: "Google Vertex AI", DefaultBaseURL: "us-central1",
		Description:     "Vertex AI Gemini with service-account OAuth (base_url = region).",
		SuggestedModels: []string{"gemini-3.5-flash", "gemini-2.5-flash", "gemini-2.5-pro"},
		CredentialHint:  "service account JSON",
		SupportsVision:  true, SupportsTools: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "gemini-3.5-flash", DisplayName: "Gemini 3.5 Flash (Vertex)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 2.50},
			{ModelID: "gemini-2.5-flash", DisplayName: "Gemini 2.5 Flash (Vertex)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 2.50},
			{ModelID: "gemini-2.5-pro", DisplayName: "Gemini 2.5 Pro (Vertex)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 10.00},
			{ModelID: "gemini-2.0-flash", DisplayName: "Gemini 2.0 Flash (Vertex)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
		},
	},
	{
		Type: ProviderTypeAzure, Name: "Azure OpenAI", DefaultBaseURL: "https://{resource}.openai.azure.com/",
		Description:     "Azure OpenAI deployments with api-version mapping.",
		SuggestedModels: []string{"gpt-4.1", "gpt-4o"},
		CredentialHint:  "azure api-key",
		SupportsVision:  true, SupportsTools: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "gpt-4.1", DisplayName: "GPT-4.1 (Azure)", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 8.00},
			{ModelID: "gpt-4o", DisplayName: "GPT-4o (Azure)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 10.00},
		},
	},
	{
		Type: ProviderTypeBedrock, Name: "AWS Bedrock", DefaultBaseURL: "us-east-1",
		Description:     "Bedrock Converse/ConverseStream with SigV4 (base_url = region).",
		SuggestedModels: []string{"amazon.nova-micro-v1:0", "anthropic.claude-3-5-sonnet-20241022-v2:0"},
		CredentialHint:  "accessKey:secretKey[:sessionToken]",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "anthropic.claude-3-5-sonnet-20241022-v2:0", DisplayName: "Claude 3.5 Sonnet (Bedrock)", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00},
		},
	},
	{
		Type: ProviderTypeDeepSeek, Name: "DeepSeek", DefaultBaseURL: "https://api.deepseek.com/v1",
		Description:     "DeepSeek chat with reasoning_content support. deepseek-chat / deepseek-reasoner 已于 2026-07-24 弃用，迁移到 deepseek-v4-flash / deepseek-v4-pro。",
		SuggestedModels: []string{"deepseek-v4-flash", "deepseek-v4-pro"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-v4-flash", DisplayName: "DeepSeek V4 Flash", ContextWindow: 128000, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.28},
			{ModelID: "deepseek-v4-pro", DisplayName: "DeepSeek V4 Pro", ContextWindow: 128000, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.55, DefaultOutputPrice: 2.19},
			{ModelID: "deepseek-chat", DisplayName: "DeepSeek V3 (legacy)", ContextWindow: 64000, SupportsTools: true, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.28, Deprecated: true},
			{ModelID: "deepseek-reasoner", DisplayName: "DeepSeek R1 (legacy)", ContextWindow: 64000, SupportsReason: true, DefaultInputPrice: 0.55, DefaultOutputPrice: 2.19, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeKimi, Name: "Kimi / Moonshot", DefaultBaseURL: "https://api.moonshot.cn/v1",
		Description:     "OpenAI-compatible Moonshot Kimi models. moonshot-v1* 与 kimi-k2.5 已停止新注册，平台 2026-08-31 下线；新项目请使用 kimi-k3 / kimi-k2.6。",
		SuggestedModels: []string{"kimi-k3", "kimi-k2.6"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "kimi-k3", DisplayName: "Kimi K3", ContextWindow: 262144, SupportsTools: true, DefaultInputPrice: 0.60, DefaultOutputPrice: 2.50},
			{ModelID: "kimi-k2.6", DisplayName: "Kimi K2.6", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.60, DefaultOutputPrice: 2.50},
			{ModelID: "moonshot-v1-8k", DisplayName: "Kimi 8k (legacy)", ContextWindow: 8192, SupportsTools: true, DefaultInputPrice: 1.68, DefaultOutputPrice: 1.68, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeZhipu, Name: "智谱 GLM", DefaultBaseURL: "https://open.bigmodel.cn/api/paas/v4/",
		Description:     "OpenAI-compatible Zhipu GLM models. 推荐 glm-4.6 / glm-4.5；glm-4-flash / glm-4-plus 为旧代际。",
		SuggestedModels: []string{"glm-4.6", "glm-4.5", "glm-4.6V"},
		CredentialHint:  "API key",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "glm-4.6", DisplayName: "GLM-4.6", ContextWindow: 200000, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 2.00},
			{ModelID: "glm-4.5", DisplayName: "GLM-4.5", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.00, DefaultOutputPrice: 1.00},
			{ModelID: "glm-4.6V", DisplayName: "GLM-4.6V", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 2.00},
			{ModelID: "glm-4-flash", DisplayName: "GLM-4 Flash (legacy)", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.01, DefaultOutputPrice: 0.01, Deprecated: true},
			{ModelID: "glm-4-plus", DisplayName: "GLM-4 Plus (legacy)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 7.00, DefaultOutputPrice: 7.00, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeQwen, Name: "通义千问 Qwen", DefaultBaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Description:     "Alibaba Qwen via DashScope compatible-mode. qwen-max / qwen-plus 为旧代际，优先 qwen3.7 / qwen3.6 系列。",
		SuggestedModels: []string{"qwen3.7-max", "qwen3.7-plus", "qwen3.6-plus", "qwen-turbo"},
		CredentialHint:  "DashScope API key",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "qwen3.7-max", DisplayName: "Qwen3.7 Max", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.80, DefaultOutputPrice: 8.40},
			{ModelID: "qwen3.7-plus", DisplayName: "Qwen3.7 Plus", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
			{ModelID: "qwen3.6-plus", DisplayName: "Qwen3.6 Plus", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
			{ModelID: "qwen-max", DisplayName: "Qwen Max (legacy)", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 2.80, DefaultOutputPrice: 8.40, Deprecated: true},
			{ModelID: "qwen-plus", DisplayName: "Qwen Plus (legacy)", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeBailian, Name: "阿里百炼", DefaultBaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Description:     "DashScope Bailian compatible endpoint.",
		SuggestedModels: []string{"qwen3.7-max", "qwen3.7-plus", "qwen3.6-plus"},
		CredentialHint:  "DashScope API key",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "qwen3.7-max", DisplayName: "Qwen3.7 Max (Bailian)", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.80, DefaultOutputPrice: 8.40},
			{ModelID: "qwen3.7-plus", DisplayName: "Qwen3.7 Plus (Bailian)", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
			{ModelID: "qwen3.6-plus", DisplayName: "Qwen3.6 Plus (Bailian)", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
		},
	},
	{
		Type: ProviderTypeVolcengine, Name: "火山引擎豆包", DefaultBaseURL: "https://ark.cn-beijing.volces.com/api/v3",
		Description:     "Volcengine Ark (Doubao) OpenAI-compatible endpoint.",
		SuggestedModels: []string{"doubao-pro-32k", "doubao-lite-32k"},
		CredentialHint:  "Ark API key",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "doubao-pro-32k", DisplayName: "Doubao Pro 32k", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0.11, DefaultOutputPrice: 0.28},
		},
	},
	{
		Type: ProviderTypeQianfan, Name: "百度文心千帆", DefaultBaseURL: "https://aip.baidubce.com",
		Description:     "Baidu Qianfan Wenxin models (access token in credential).",
		SuggestedModels: []string{"ernie-4.0-8k", "ernie-3.5-8k"},
		CredentialHint:  "API Key:Secret Key",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "ernie-4.0-8k", DisplayName: "ERNIE 4.0 8K", ContextWindow: 8192, SupportsTools: true, DefaultInputPrice: 4.20, DefaultOutputPrice: 12.60},
		},
	},
	{
		Type: ProviderTypeMistral, Name: "Mistral AI", DefaultBaseURL: "https://api.mistral.ai/v1",
		Description:     "OpenAI-compatible Mistral models. mistral-medium 已停用，使用 mistral-medium-3.1 / mistral-small-3.2。",
		SuggestedModels: []string{"mistral-large-latest", "mistral-medium-3.1", "mistral-small-3.2"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "mistral-large-latest", DisplayName: "Mistral Large", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 6.00},
			{ModelID: "mistral-medium-3.1", DisplayName: "Mistral Medium 3.1", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 7.50},
			{ModelID: "mistral-small-3.2", DisplayName: "Mistral Small 3.2", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.30},
		},
	},
	{
		Type: ProviderTypeCohere, Name: "Cohere", DefaultBaseURL: "https://api.cohere.com/compatibility/v1",
		Description:     "Cohere Command models via the OpenAI-compatible endpoint.",
		SuggestedModels: []string{"command-r-plus", "command-r"},
		CredentialHint:  "Cohere API key",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "command-r-plus", DisplayName: "Command R+", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 10.00},
		},
	},
	{
		Type: ProviderTypeOllama, Name: "Ollama (Local)", DefaultBaseURL: "http://localhost:11434/v1",
		Description:     "Local Ollama inference via the OpenAI-compatible endpoint.",
		SuggestedModels: []string{"llama3.1", "qwen2.5", "nomic-embed-text"},
		CredentialHint:  "none (empty ok)",
		SupportsTools:   true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "llama3.1", DisplayName: "Llama 3.1 (Local)", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.00, DefaultOutputPrice: 0.00},
		},
	},
	{
		Type: ProviderTypeYi, Name: "零一万物 Yi", DefaultBaseURL: "https://api.01.ai/v1",
		Description:     "OpenAI-compatible Yi models.",
		SuggestedModels: []string{"yi-lightning", "yi-large"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "yi-lightning", DisplayName: "Yi Lightning", ContextWindow: 16384, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.14},
		},
	},
	{
		Type: ProviderTypeBaichuan, Name: "百川 Baichuan", DefaultBaseURL: "https://api.baichuan-ai.com/v1",
		Description:     "OpenAI-compatible Baichuan models.",
		SuggestedModels: []string{"Baichuan4", "Baichuan3-Turbo"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "Baichuan4", DisplayName: "Baichuan 4", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 14.00, DefaultOutputPrice: 14.00},
		},
	},
	{
		Type: ProviderTypeHunyuan, Name: "腾讯混元 Hunyuan", DefaultBaseURL: "https://api.hunyuan.cloud.tencent.com/v1",
		Description:     "Tencent Hunyuan OpenAI-compatible endpoint.",
		SuggestedModels: []string{"hunyuan-turbo", "hunyuan-pro"},
		CredentialHint:  "Tencent API key",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "hunyuan-turbo", DisplayName: "Hunyuan Turbo", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0.42, DefaultOutputPrice: 1.26},
		},
	},
	{
		Type: ProviderTypeCompatible, Name: "OpenAI Compatible", DefaultBaseURL: "https://api.example.com/v1",
		Description:     "Any OpenAI-compatible upstream (vLLM, TGI, proxies).",
		SuggestedModels: []string{"custom-model"},
		CredentialHint:  "Bearer token",
		SupportsVision:  true, SupportsTools: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "custom-model", DisplayName: "Custom Model", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0.00, DefaultOutputPrice: 0.00},
		},
	},
}

// TemplateForType returns the catalog entry for a provider type.
func TemplateForType(t ProviderType) *ProviderTemplate {
	for i := range ProviderTemplates {
		if ProviderTemplates[i].Type == t {
			return &ProviderTemplates[i]
		}
	}
	return nil
}

// LookupModelDefaultPrice looks up the catalog default input and output price
// ($/1M tokens) for a given model ID across all shipped templates.
func LookupModelDefaultPrice(modelID string) (inputPrice, outputPrice float64, found bool) {
	if modelID == "" {
		return 0, 0, false
	}
	for _, t := range ProviderTemplates {
		for _, m := range t.Models {
			if m.ModelID == modelID {
				return m.DefaultInputPrice, m.DefaultOutputPrice, true
			}
		}
	}
	return 0, 0, false
}
