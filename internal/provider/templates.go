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

// ProviderTemplates is the TokenHub / NewAPI aligned live provider catalog.
var ProviderTemplates = []ProviderTemplate{
	{
		Type: ProviderTypeDeepSeek, Name: "DeepSeek 官方", DefaultBaseURL: "https://api.deepseek.com/v1",
		Description:     "DeepSeek 官方 API（支持 deepseek-chat V3 与 deepseek-reasoner R1 深度思考）。",
		SuggestedModels: []string{"deepseek-chat", "deepseek-reasoner"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-chat", DisplayName: "DeepSeek V3 (chat)", ContextWindow: 64000, SupportsTools: true, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.28},
			{ModelID: "deepseek-reasoner", DisplayName: "DeepSeek R1 (reasoner)", ContextWindow: 64000, SupportsReason: true, DefaultInputPrice: 0.55, DefaultOutputPrice: 2.19},
		},
	},
	{
		Type: ProviderTypeOpenAI, Name: "OpenAI Official", DefaultBaseURL: "https://api.openai.com/v1",
		Description:     "OpenAI 官方通用 API（gpt-4o, gpt-4o-mini, o1, o3-mini, embeddings）。",
		SuggestedModels: []string{"gpt-4o", "gpt-4o-mini", "o3-mini", "o1", "text-embedding-3-small"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsReason: true, SupportsEmbed: true, SupportsStream: true, SupportsImage: true, SupportsAudio: true,
		Models: []ModelTemplate{
			{ModelID: "gpt-4o", DisplayName: "GPT-4o", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 2.50, DefaultOutputPrice: 10.00},
			{ModelID: "gpt-4o-mini", DisplayName: "GPT-4o Mini", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.15, DefaultOutputPrice: 0.60},
			{ModelID: "o3-mini", DisplayName: "o3-mini Reasoning", ContextWindow: 200000, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 1.10, DefaultOutputPrice: 4.40},
			{ModelID: "o1", DisplayName: "o1 Reasoning", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, SupportsReason: true, DefaultInputPrice: 15.00, DefaultOutputPrice: 60.00},
			{ModelID: "o1-mini", DisplayName: "o1-mini", ContextWindow: 128000, SupportsReason: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 12.00},
			{ModelID: "text-embedding-3-small", DisplayName: "Text Embedding 3 Small", ContextWindow: 8191, DefaultInputPrice: 0.02, DefaultOutputPrice: 0.00},
			{ModelID: "text-embedding-3-large", DisplayName: "Text Embedding 3 Large", ContextWindow: 8191, DefaultInputPrice: 0.13, DefaultOutputPrice: 0.00},
		},
	},
	{
		Type: ProviderTypeAnthropic, Name: "Anthropic Claude", DefaultBaseURL: "https://api.anthropic.com",
		Description:     "Anthropic Claude 官方 Messages API (Claude 3.5 Sonnet / Haiku / Opus)。",
		SuggestedModels: []string{"claude-3-5-sonnet-20241022", "claude-3-5-haiku-20241022", "claude-3-opus-20240229"},
		CredentialHint:  "sk-ant-...",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "claude-3-5-sonnet-20241022", DisplayName: "Claude 3.5 Sonnet", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 3.00, DefaultOutputPrice: 15.00},
			{ModelID: "claude-3-5-haiku-20241022", DisplayName: "Claude 3.5 Haiku", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.00, DefaultOutputPrice: 5.00},
			{ModelID: "claude-3-opus-20240229", DisplayName: "Claude 3 Opus", ContextWindow: 200000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 15.00, DefaultOutputPrice: 75.00},
		},
	},
	{
		Type: ProviderTypeGemini, Name: "Google Gemini", DefaultBaseURL: "https://generativelanguage.googleapis.com",
		Description:     "Google Gemini API (Gemini 2.0 Flash, Gemini 1.5 Pro)。",
		SuggestedModels: []string{"gemini-2.0-flash", "gemini-1.5-pro", "gemini-1.5-flash"},
		CredentialHint:  "AIza...",
		SupportsVision:  true, SupportsTools: true, SupportsEmbed: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "gemini-2.0-flash", DisplayName: "Gemini 2.0 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.10, DefaultOutputPrice: 0.40},
			{ModelID: "gemini-1.5-pro", DisplayName: "Gemini 1.5 Pro", ContextWindow: 2097152, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 1.25, DefaultOutputPrice: 5.00},
			{ModelID: "gemini-1.5-flash", DisplayName: "Gemini 1.5 Flash", ContextWindow: 1048576, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 0.075, DefaultOutputPrice: 0.30},
		},
	},
	{
		Type: ProviderTypeKimi, Name: "Kimi / Moonshot (月之暗面)", DefaultBaseURL: "https://api.moonshot.cn/v1",
		Description:     "Moonshot Kimi 官方开放平台 (moonshot-v1-8k / 32k / 128k)。",
		SuggestedModels: []string{"moonshot-v1-8k", "moonshot-v1-32k", "moonshot-v1-128k"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "moonshot-v1-8k", DisplayName: "Moonshot Kimi 8k", ContextWindow: 8192, SupportsTools: true, DefaultInputPrice: 1.68, DefaultOutputPrice: 1.68},
			{ModelID: "moonshot-v1-32k", DisplayName: "Moonshot Kimi 32k", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 3.36, DefaultOutputPrice: 3.36},
			{ModelID: "moonshot-v1-128k", DisplayName: "Moonshot Kimi 128k", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 8.40, DefaultOutputPrice: 8.40},
		},
	},
	{
		Type: ProviderTypeZhipu, Name: "智谱 GLM", DefaultBaseURL: "https://open.bigmodel.cn/api/paas/v4/",
		Description:     "智谱 GLM-4 官方平台 (glm-4-flash, glm-4-plus, glm-4v)。",
		SuggestedModels: []string{"glm-4-flash", "glm-4-plus", "glm-4v"},
		CredentialHint:  "API key",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "glm-4-flash", DisplayName: "GLM-4 Flash (免费/低成本)", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0.01, DefaultOutputPrice: 0.01},
			{ModelID: "glm-4-plus", DisplayName: "GLM-4 Plus", ContextWindow: 128000, SupportsVision: true, SupportsTools: true, DefaultInputPrice: 7.00, DefaultOutputPrice: 7.00},
			{ModelID: "glm-4v", DisplayName: "GLM-4 Vision", ContextWindow: 128000, SupportsVision: true, DefaultInputPrice: 7.00, DefaultOutputPrice: 7.00},
		},
	},
	{
		Type: ProviderTypeQwen, Name: "通义千问 Qwen (DashScope)", DefaultBaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Description:     "阿里 DashScope 官方兼容接口 (qwen-max, qwen-plus, qwen-turbo)。",
		SuggestedModels: []string{"qwen-max", "qwen-plus", "qwen-turbo"},
		CredentialHint:  "sk-...",
		SupportsVision:  true, SupportsTools: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "qwen-max", DisplayName: "Qwen Max", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 2.80, DefaultOutputPrice: 8.40},
			{ModelID: "qwen-plus", DisplayName: "Qwen Plus", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
			{ModelID: "qwen-turbo", DisplayName: "Qwen Turbo", ContextWindow: 131072, SupportsTools: true, DefaultInputPrice: 0.04, DefaultOutputPrice: 0.12},
		},
	},
	{
		Type: ProviderTypeCompatible, Name: "OpenAI Compatible / 硅基流动", DefaultBaseURL: "https://api.siliconflow.cn/v1",
		Description:     "适用于 SiliconFlow (硅基流动), vLLM, Ollama, LocalAI 等任何 OpenAI 兼容中转服务。",
		SuggestedModels: []string{"deepseek-ai/DeepSeek-V3", "deepseek-ai/DeepSeek-R1", "Qwen/Qwen2.5-72B-Instruct"},
		CredentialHint:  "sk-...",
		SupportsTools:   true, SupportsReason: true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-ai/DeepSeek-V3", DisplayName: "SiliconFlow DeepSeek V3", ContextWindow: 64000, SupportsTools: true, DefaultInputPrice: 0.14, DefaultOutputPrice: 0.28},
			{ModelID: "deepseek-ai/DeepSeek-R1", DisplayName: "SiliconFlow DeepSeek R1", ContextWindow: 64000, SupportsReason: true, DefaultInputPrice: 0.55, DefaultOutputPrice: 2.19},
			{ModelID: "Qwen/Qwen2.5-72B-Instruct", DisplayName: "SiliconFlow Qwen 2.5 72B", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0.56, DefaultOutputPrice: 1.68},
		},
	},
	{
		Type: ProviderTypeVolcengine, Name: "火山引擎豆包 (Ark)", DefaultBaseURL: "https://ark.cn-beijing.volces.com/api/v3",
		Description:     "火山引擎 Ark 豆包大模型方舟平台 (doubao-pro-32k, doubao-lite-32k)。",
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
		Description:     "本地部署的 Ollama 服务 (llama3.3, deepseek-r1:8b, qwen2.5)。",
		SuggestedModels: []string{"deepseek-r1:8b", "llama3.3", "qwen2.5"},
		CredentialHint:  "ollama (optional)",
		SupportsTools:   true, SupportsStream: true,
		Models: []ModelTemplate{
			{ModelID: "deepseek-r1:8b", DisplayName: "Ollama DeepSeek-R1 8B", ContextWindow: 32768, SupportsReason: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "llama3.3", DisplayName: "Ollama Llama 3.3", ContextWindow: 128000, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
			{ModelID: "qwen2.5", DisplayName: "Ollama Qwen 2.5", ContextWindow: 32768, SupportsTools: true, DefaultInputPrice: 0, DefaultOutputPrice: 0},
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
