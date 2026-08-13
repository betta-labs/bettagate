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

// ProviderTemplates is the TokenHub (astaxie/TokenHub data/model-catalog.yaml) standard catalog.
var ProviderTemplates = []ProviderTemplate{
	{
		Type: ProviderTypeDeepSeek, Name: "DeepSeek", DefaultBaseURL: "https://api.deepseek.com/v1",
		Description:     "Official DeepSeek API (deepseek-v4-flash, deepseek-v4-pro).",
		SuggestedModels: []string{"deepseek-v4-flash", "deepseek-v4-pro"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-v4-flash", DisplayName: "DeepSeek V4 Flash", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.28},
			{ModelID: "deepseek-v4-pro", DisplayName: "DeepSeek V4 Pro", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.435, DefaultOutputPrice: 0.87},
			{ModelID: "deepseek-chat", DisplayName: "DeepSeek V3 (legacy alias)", ContextWindow: 64000, SupportsTools: true, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.28, Deprecated: true},
			{ModelID: "deepseek-reasoner", DisplayName: "DeepSeek R1 (legacy alias)", ContextWindow: 64000, SupportsReason: true, DefaultInputPrice: 0.55, DefaultOutputPrice: 2.19, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeOpenAI, Name: "OpenAI Official", DefaultBaseURL: "https://api.openai.com/v1",
		Description:     "OpenAI Official API (gpt-5.5, gpt-5, gpt-4.1, gpt-4.1-nano, o3, text-embedding-3-small).",
		SuggestedModels: []string{"gpt-5.5", "gpt-5", "gpt-4.1", "gpt-4.1-nano", "o3", "text-embedding-3-small"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsEmbed: true, SupportsStream: true, SupportsImage: true, SupportsAudio: true,
		Models: []ModelTemplate{
			{ModelID: "gpt-5.5", DisplayName: "GPT-5.5 Flagship", ContextWindow: 1050000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 47.50, DefaultOutputPrice: 285.00},
			{ModelID: "gpt-5", DisplayName: "GPT-5", ContextWindow: 400000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 10.00},
			{ModelID: "gpt-5-nano", DisplayName: "GPT-5 Nano", ContextWindow: 400000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.05, DefaultOutputPrice: 0.40},
			{ModelID: "gpt-4.1", DisplayName: "GPT-4.1", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 8.00},
			{ModelID: "gpt-4.1-nano", DisplayName: "GPT-4.1 Nano", ContextWindow: 1047576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.95, DefaultOutputPrice: 3.80},
			{ModelID: "o3", DisplayName: "o3 Reasoning", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 8.00},
			{ModelID: "text-embedding-3-small", DisplayName: "Text Embedding 3 Small", ContextWindow: 8191, DefaultInputPrice: 0.02, DefaultOutputPrice: 0.00},
			{ModelID: "gpt-4o", DisplayName: "GPT-4o (legacy)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 10.00, Deprecated: true},
			{ModelID: "gpt-4o-mini", DisplayName: "GPT-4o Mini (legacy)", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.15, DefaultOutputPrice: 0.60, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeAnthropic, Name: "Anthropic Claude", DefaultBaseURL: "https://api.anthropic.com",
		Description:     "Anthropic Claude API (claude-fable-5, claude-sonnet-5, claude-opus-4-8, claude-opus-4-7).",
		SuggestedModels: []string{"claude-fable-5", "claude-sonnet-5", "claude-opus-4-8", "claude-opus-4-7"},
		CredentialHint:  "sk-ant-...",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "claude-fable-5", DisplayName: "Claude Fable 5", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 100.00, DefaultOutputPrice: 500.00},
			{ModelID: "claude-sonnet-5", DisplayName: "Claude Sonnet 5", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 20.00, DefaultOutputPrice: 100.00},
			{ModelID: "claude-opus-4-8", DisplayName: "Claude Opus 4.8", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 47.50, DefaultOutputPrice: 237.50},
			{ModelID: "claude-opus-4-7", DisplayName: "Claude Opus 4.7", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 47.50, DefaultOutputPrice: 237.50},
			{ModelID: "claude-3-5-sonnet-20241022", DisplayName: "Claude 3.5 Sonnet (legacy)", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeGemini, Name: "Google Gemini", DefaultBaseURL: "https://generativelanguage.googleapis.com",
		Description:     "Google Gemini API (gemini-3.5-flash, gemini-3.1-pro-preview, gemini-3.1-flash-lite, gemini-2.5-flash).",
		SuggestedModels: []string{"gemini-3.5-flash", "gemini-3.1-pro-preview", "gemini-3.1-flash-lite", "gemini-2.5-flash"},
		CredentialHint:  "AIza...",
		SupportsVision:  true, SupportsTools: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "gemini-3.5-flash", DisplayName: "Gemini 3.5 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 14.25, DefaultOutputPrice: 85.50},
			{ModelID: "gemini-3.1-pro-preview", DisplayName: "Gemini 3.1 Pro (Preview)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 19.00, DefaultOutputPrice: 114.00},
			{ModelID: "gemini-3.1-flash-lite", DisplayName: "Gemini 3.1 Flash-Lite", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
			{ModelID: "gemini-2.5-flash", DisplayName: "Gemini 2.5 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.30, DefaultOutputPrice: 2.50},
			{ModelID: "gemini-2.5-pro", DisplayName: "Gemini 2.5 Pro", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 10.00},
			{ModelID: "gemini-2.0-flash", DisplayName: "Gemini 2.0 Flash (legacy)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeKimi, Name: "Kimi / Moonshot (月之暗面)", DefaultBaseURL: "https://api.moonshot.cn/v1",
		Description:     "Moonshot Kimi API Platform (kimi-k3, kimi-k3-256k, moonshotai/kimi-k2.7-code, kimi-k2.6).",
		SuggestedModels: []string{"kimi-k3", "kimi-k3-256k", "moonshotai/kimi-k2.7-code", "kimi-k2.6"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "kimi-k3", DisplayName: "Kimi K3 (1M Flagship)", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00},
			{ModelID: "kimi-k3-256k", DisplayName: "Kimi K3 256K", ContextWindow: 262144, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.95, DefaultOutputPrice: 4.00},
			{ModelID: "moonshotai/kimi-k2.7-code", DisplayName: "Kimi K2.7 Code", ContextWindow: 262144, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.95, DefaultOutputPrice: 4.00},
			{ModelID: "kimi-k2.6", DisplayName: "Kimi K2.6", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.60, DefaultOutputPrice: 2.50},
			{ModelID: "moonshot-v1-8k", DisplayName: "Kimi 8k (legacy)", ContextWindow: 8192, SupportsTools: true, DefaultInputPrice: 1.68, DefaultOutputPrice: 1.68, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeZhipu, Name: "智谱 GLM / Z.AI", DefaultBaseURL: "https://open.bigmodel.cn/api/paas/v4/",
		Description:     "智谱 GLM / Z.AI 平台 (zai-org/glm-5.2, glm-4.6, glm-4.5, glm-4.6V).",
		SuggestedModels: []string{"zai-org/glm-5.2", "glm-4.6", "glm-4.5", "glm-4.6V"},
		CredentialHint:  "API key",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "zai-org/glm-5.2", DisplayName: "GLM 5.2 (Z.AI 1M)", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 14.00, DefaultOutputPrice: 44.00},
			{ModelID: "glm-4.6", DisplayName: "GLM-4.6", ContextWindow: 200000, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 2.00},
			{ModelID: "glm-4.5", DisplayName: "GLM-4.5", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.00, DefaultOutputPrice: 1.00},
			{ModelID: "glm-4.6V", DisplayName: "GLM-4.6V", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.00, DefaultOutputPrice: 2.00},
			{ModelID: "glm-4-flash", DisplayName: "GLM-4 Flash (legacy)", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.01, DefaultOutputPrice: 0.01, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeQwen, Name: "通义千问 Qwen (DashScope)", DefaultBaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Description:     "阿里 DashScope 官方兼容接口 (qwen3.7-max, qwen3.7-plus, qwen3.6-plus).",
		SuggestedModels: []string{"qwen3.7-max", "qwen3.7-plus", "qwen3.6-plus"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "qwen3.7-max", DisplayName: "Qwen3.7 Max", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 2.80, DefaultOutputPrice: 8.40},
			{ModelID: "qwen3.7-plus", DisplayName: "Qwen3.7 Plus", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
			{ModelID: "qwen3.6-plus", DisplayName: "Qwen3.6 Plus", ContextWindow: 262144, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
			{ModelID: "qwen-max", DisplayName: "Qwen Max (legacy)", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 2.80, DefaultOutputPrice: 8.40, Deprecated: true},
		},
	},
	{
		Type: ProviderTypeCompatible, Name: "OpenAI Compatible / 硅基流动 / TokenHub Hub", DefaultBaseURL: "https://api.siliconflow.cn/v1",
		Description:     "OpenAI 兼容平台 (deepseek/deepseek-v4-flash, deepseek/deepseek-v4-pro, minimax/minimax-m3, grok-4-fast-reasoning).",
		SuggestedModels: []string{"deepseek/deepseek-v4-flash", "deepseek/deepseek-v4-pro", "minimax/minimax-m3", "grok-4-fast-reasoning"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek/deepseek-v4-flash", DisplayName: "Deepseek V4 Flash", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.40, DefaultOutputPrice: 2.80},
			{ModelID: "deepseek/deepseek-v4-pro", DisplayName: "Deepseek V4 Pro", ContextWindow: 1048576, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 4.35, DefaultOutputPrice: 8.70},
			{ModelID: "minimax/minimax-m3", DisplayName: "MiniMax M3 (1M)", ContextWindow: 1000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 12.00},
			{ModelID: "grok-4-fast-reasoning", DisplayName: "Grok 4 Fast Reasoning", ContextWindow: 2000000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.90, DefaultOutputPrice: 4.75},
		},
	},
	{
		Type: ProviderTypeVolcengine, Name: "火山引擎豆包 (Ark)", DefaultBaseURL: "https://ark.cn-beijing.volces.com/api/v3",
		Description:     "火山引擎 Ark 豆包大模型方舟平台 (doubao-pro-32k, doubao-lite-32k).",
		SuggestedModels: []string{"doubao-pro-32k", "doubao-lite-32k"},
		CredentialHint:  "Ark API key",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "doubao-pro-32k", DisplayName: "Doubao Pro 32k", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0.11, DefaultOutputPrice: 0.28},
			{ModelID: "doubao-lite-32k", DisplayName: "Doubao Lite 32k", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0.04, DefaultOutputPrice: 0.10},
		},
	},
	{
		Type: ProviderTypeOllama, Name: "Ollama Local", DefaultBaseURL: "http://localhost:11434/v1",
		Description:     "Ollama 本地服务 (deepseek-v4-flash, llama3.3, qwen3.6).",
		SuggestedModels: []string{"deepseek-v4-flash", "llama3.3", "qwen3.6"},
		CredentialHint:  "ollama (optional)",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-v4-flash", DisplayName: "Ollama DeepSeek-V4-Flash", ContextWindow: 32768, SupportsReason: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "llama3.3", DisplayName: "Ollama Llama 3.3", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "qwen3.6", DisplayName: "Ollama Qwen 3.6", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
		},
	},
}

// TemplateForType returns the ProviderTemplate for the specified provider type, or nil.
func TemplateForType(t ProviderType) *ProviderTemplate {
	for i := range ProviderTemplates {
		if ProviderTemplates[i].Type == t {
			return &ProviderTemplates[i]
		}
	}
	return nil
}

// LookupModelDefaultPrice looks up the default input/output pricing per 1M tokens from shipped templates.
func LookupModelDefaultPrice(modelID string) (inputPrice, outputPrice float64, found bool) {
	for _, pt := range ProviderTemplates {
		for _, m := range pt.Models {
			if m.ModelID == modelID {
				return m.DefaultInputPrice, m.DefaultOutputPrice, true
			}
		}
	}
	return 0, 0, false
}
