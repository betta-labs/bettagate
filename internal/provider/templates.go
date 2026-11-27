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

// ProviderTemplates is the baseline bootstrap catalog (synced to late-2026
// active vendor lineups; runtime updates can override via BG_MODEL_CATALOG_PATH
// or live upstream /models discovery).
var ProviderTemplates = []ProviderTemplate{
	{
		Type: ProviderTypeOpenAI, Name: "OpenAI Official", DefaultBaseURL: "https://api.openai.com/v1",
		Description:     "OpenAI Platform API (gpt-6.2-astra, gpt-6.2-sol, gpt-6-luna, text-embedding-3-small).",
		SuggestedModels: []string{"gpt-6.2-astra", "gpt-6.2-sol", "gpt-6-luna", "text-embedding-3-small"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsEmbed: true, SupportsStream: true, SupportsImage: true, SupportsAudio: true,
		Models: []ModelTemplate{
			{ModelID: "gpt-6.2-astra", DisplayName: "GPT-6.2 Astra", ContextWindow: 1050000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 8.00, DefaultOutputPrice: 40.00},
			{ModelID: "gpt-6.2-sol", DisplayName: "GPT-6.2 Sol", ContextWindow: 1050000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 10.00},
			{ModelID: "gpt-6-luna", DisplayName: "GPT-6 Luna", ContextWindow: 1050000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.50},
			{ModelID: "text-embedding-3-small", DisplayName: "Text Embedding 3 Small", ContextWindow: 8191, DefaultInputPrice: 0.02, DefaultOutputPrice: 0.00},
			{ModelID: "text-embedding-3-large", DisplayName: "Text Embedding 3 Large", ContextWindow: 8191, DefaultInputPrice: 0.13, DefaultOutputPrice: 0.00},
			{ModelID: "gpt-4.1", DisplayName: "GPT-4.1 (legacy)", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 8.00, Deprecated: true},
			{ModelID: "gpt-4o", DisplayName: "GPT-4o (legacy)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 10.00, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeAnthropic, Name: "Anthropic Claude", DefaultBaseURL: "https://api.anthropic.com",
		Description:     "Anthropic Claude API (claude-fable-5.2, claude-opus-5.5, claude-sonnet-5.5, claude-haiku-5.5).",
		SuggestedModels: []string{"claude-fable-5.2", "claude-opus-5.5", "claude-sonnet-5.5", "claude-haiku-5.5"},
		CredentialHint:  "sk-ant-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "claude-fable-5.2", DisplayName: "Claude Fable 5.2", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 8.00, DefaultOutputPrice: 40.00},
			{ModelID: "claude-opus-5.5", DisplayName: "Claude Opus 5.5", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 4.00, DefaultOutputPrice: 20.00},
			{ModelID: "claude-sonnet-5.5", DisplayName: "Claude Sonnet 5.5", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 10.00},
			{ModelID: "claude-haiku-5.5", DisplayName: "Claude Haiku 5.5", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.50},
		},
	},
	{
		Type: ProviderTypeGemini, Name: "Google Gemini", DefaultBaseURL: "https://generativelanguage.googleapis.com",
		Description:     "Google Gemini API (gemini-4-argon, gemini-4-neon, gemini-4-hydrogen, gemini-3.8-flash).",
		SuggestedModels: []string{"gemini-4-argon", "gemini-4-neon", "gemini-4-hydrogen", "gemini-3.8-flash"},
		CredentialHint:  "AIza...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "gemini-4-argon", DisplayName: "Gemini 4 Argon", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 10.00},
			{ModelID: "gemini-4-neon", DisplayName: "Gemini 4 Neon", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00},
			{ModelID: "gemini-4-hydrogen", DisplayName: "Gemini 4 Hydrogen", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.50, DefaultOutputPrice: 7.50},
			{ModelID: "gemini-3.8-flash", DisplayName: "Gemini 3.8 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.75, DefaultOutputPrice: 3.75},
			{ModelID: "gemini-3.5-flash-lite", DisplayName: "Gemini 3.5 Flash-Lite", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 2.50},
			{ModelID: "gemini-3.1-pro-preview", DisplayName: "Gemini 3.1 Pro (Preview)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 12.00},
		},
	},
	{
		Type: ProviderTypeDeepSeek, Name: "DeepSeek", DefaultBaseURL: "https://api.deepseek.com/v1",
		Description:     "Official DeepSeek API (deepseek-flash, deepseek-v4-pro).",
		SuggestedModels: []string{"deepseek-flash", "deepseek-v4-pro"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-flash", DisplayName: "DeepSeek V4.1 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 1.20},
			{ModelID: "deepseek-v4-pro", DisplayName: "DeepSeek V4 Pro", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.32, DefaultOutputPrice: 3.96},
			{ModelID: "deepseek-chat", DisplayName: "DeepSeek Chat (alias)", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 1.20, Deprecated: true},
			{ModelID: "deepseek-reasoner", DisplayName: "DeepSeek Reasoner (alias)", ContextWindow: 128000, SupportsReason: true, DefaultInputPrice: 1.32, DefaultOutputPrice: 3.96, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeKimi, Name: "Kimi / Moonshot (月之暗面)", DefaultBaseURL: "https://api.moonshot.cn/v1",
		Description:     "Moonshot Kimi API Platform (kimi-k3.1-pro, kimi-k3.1-pro-highspeed, kimi-k3).",
		SuggestedModels: []string{"kimi-k3.1-pro", "kimi-k3", "kimi-k2.7-code"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "kimi-k3.1-pro", DisplayName: "Kimi K3.1 Pro (1M)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 10.00},
			{ModelID: "kimi-k3.1-pro-highspeed", DisplayName: "Kimi K3.1 Pro Highspeed", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 4.00, DefaultOutputPrice: 20.00},
			{ModelID: "kimi-k3", DisplayName: "Kimi K3 (1M)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00},
			{ModelID: "kimi-k2.7-code", DisplayName: "Kimi K2.7 Code", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.95, DefaultOutputPrice: 4.00},
		},
	},
	{
		Type: ProviderTypeZhipu, Name: "智谱 GLM / Z.AI", DefaultBaseURL: "https://open.bigmodel.cn/api/paas/v4/",
		Description:     "智谱 GLM / Z.AI 平台 (glm-5.3, glm-5.3-flash).",
		SuggestedModels: []string{"glm-5.3", "glm-5.3-flash"},
		CredentialHint:  "API key",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "glm-5.3", DisplayName: "GLM-5.3 Flagship", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.40, DefaultOutputPrice: 4.40},
			{ModelID: "glm-5.3-flash", DisplayName: "GLM-5.3 Flash", ContextWindow: 262144, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.15, DefaultOutputPrice: 0.50},
			{ModelID: "glm-4.5-flash", DisplayName: "GLM-4.5 Flash (Free Tier)", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.00, DefaultOutputPrice: 0.00},
		},
	},
	{
		Type: ProviderTypeQwen, Name: "通义千问 Qwen (DashScope)", DefaultBaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Description:     "阿里 DashScope 官方兼容接口 (qwen4-max, qwen3.8-max, qwen3.5-plus, qwen-flash).",
		SuggestedModels: []string{"qwen4-max", "qwen3.8-max", "qwen3.5-plus", "qwen-flash"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "qwen4-max", DisplayName: "Qwen4 Max (1M)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.50, DefaultOutputPrice: 4.50},
			{ModelID: "qwen3.8-max", DisplayName: "Qwen3.8 Max", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 6.00},
			{ModelID: "qwen3.5-plus", DisplayName: "Qwen3.5 Plus", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.40, DefaultOutputPrice: 1.20},
			{ModelID: "qwen-flash", DisplayName: "Qwen Flash", ContextWindow: 262144, SupportsTools: true, DefaultInputPrice: 0.05, DefaultOutputPrice: 0.20},
		},
	},
	{
		Type: ProviderTypeVolcengine, Name: "火山引擎豆包 (Ark)", DefaultBaseURL: "https://ark.cn-beijing.volces.com/api/v3",
		Description:     "火山引擎 Ark 豆包方舟平台 (Doubao-Seed-2.1-pro, Doubao-Seed-2.1-turbo, Doubao-Seed-2.1-lite).",
		SuggestedModels: []string{"Doubao-Seed-2.1-pro", "Doubao-Seed-2.1-turbo", "Doubao-Seed-2.1-lite"},
		CredentialHint:  "Ark API key",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "Doubao-Seed-2.1-pro", DisplayName: "Doubao Seed 2.1 Pro", ContextWindow: 262144, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.85, DefaultOutputPrice: 1.70},
			{ModelID: "Doubao-Seed-2.1-turbo", DisplayName: "Doubao Seed 2.1 Turbo", ContextWindow: 262144, SupportsTools: true, DefaultInputPrice: 0.20, DefaultOutputPrice: 0.60},
			{ModelID: "Doubao-Seed-2.1-lite", DisplayName: "Doubao Seed 2.1 Lite", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.05, DefaultOutputPrice: 0.15},
		},
	},
	{
		Type: ProviderTypeMistral, Name: "Mistral AI", DefaultBaseURL: "https://api.mistral.ai/v1",
		Description:     "Mistral AI La Plateforme (mistral-large-4, mistral-medium-3.5, mistral-small-4).",
		SuggestedModels: []string{"mistral-large-4", "mistral-medium-3.5", "mistral-small-4"},
		CredentialHint:  "Mistral API key",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "mistral-large-4", DisplayName: "Mistral Large 4", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.70, DefaultOutputPrice: 2.10},
			{ModelID: "mistral-medium-3.5", DisplayName: "Mistral Medium 3.5", ContextWindow: 262144, SupportsTools: true, DefaultInputPrice: 1.50, DefaultOutputPrice: 7.50},
			{ModelID: "mistral-small-4", DisplayName: "Mistral Small 4", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.15, DefaultOutputPrice: 0.60},
		},
	},
	{
		Type: ProviderTypeCohere, Name: "Cohere", DefaultBaseURL: "https://api.cohere.ai/compatibility/v1",
		Description:     "Cohere Enterprise RAG & Rerank (command-a-plus, command-r, rerank-v4.0-pro).",
		SuggestedModels: []string{"command-a-plus", "command-r", "command-r-7b"},
		CredentialHint:  "Cohere API key",
		SupportsTools:   true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "command-a-plus", DisplayName: "Command A+", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.00, DefaultOutputPrice: 0.00},
			{ModelID: "command-r", DisplayName: "Command R", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.15, DefaultOutputPrice: 0.60},
			{ModelID: "command-r-7b", DisplayName: "Command R7B", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.0375, DefaultOutputPrice: 0.15},
		},
	},
	{
		Type: ProviderTypeCompatible, Name: "OpenAI Compatible / xAI / SiliconFlow / vLLM", DefaultBaseURL: "https://api.x.ai/v1",
		Description:     "通用 OpenAI 兼容接入（xAI Grok, SiliconFlow, OpenRouter, vLLM, SGLang；支持实时 /models 发现）。",
		SuggestedModels: []string{"grok-4.7", "grok-4.6", "deepseek-ai/DeepSeek-V4"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "grok-4.7", DisplayName: "Grok 4.7", ContextWindow: 500000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 6.00},
			{ModelID: "grok-4.6", DisplayName: "Grok 4.6", ContextWindow: 500000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 6.00},
		},
	},
	{
		Type: ProviderTypeOllama, Name: "Ollama Local", DefaultBaseURL: "http://localhost:11434/v1",
		Description:     "Ollama 本地推理服务（deepseek-r1:8b, qwen3.8:27b, qwen3.5:9b, gpt-oss:20b；支持实时 /models 发现）。",
		SuggestedModels: []string{"deepseek-r1:8b", "qwen3.8:27b", "qwen3.5:9b", "gpt-oss:20b"},
		CredentialHint:  "ollama (optional)",
		SupportsTools:   true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-r1:8b", DisplayName: "Ollama DeepSeek-R1 8B", ContextWindow: 131072, SupportsReason: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "qwen3.8:27b", DisplayName: "Ollama Qwen 3.8 27B", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "qwen3.5:9b", DisplayName: "Ollama Qwen 3.5 9B", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "gpt-oss:20b", DisplayName: "Ollama GPT-OSS 20B", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
		},
	},
}

// TemplateForType returns the ProviderTemplate for the specified provider type, or nil.
func TemplateForType(t ProviderType) *ProviderTemplate {
	templates := GetCatalogTemplates()
	for i := range templates {
		if templates[i].Type == t {
			return &templates[i]
		}
	}
	return nil
}

// LookupModelDefaultPrice looks up the default input/output pricing per 1M tokens from the active catalog.
func LookupModelDefaultPrice(modelID string) (inputPrice, outputPrice float64, found bool) {
	return LookupDynamicModelDefaultPrice(modelID)
}
