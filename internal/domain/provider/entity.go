package provider

import "time"

type ProviderType string

const (
	ProviderOpenAI     ProviderType = "openai"
	ProviderAnthropic  ProviderType = "anthropic"
	ProviderGemini     ProviderType = "gemini"
	ProviderCompatible ProviderType = "openai-compatible"

	// Domestic LLMs & Cloud Adapters
	ProviderDeepSeek   ProviderType = "deepseek"
	ProviderKimi       ProviderType = "kimi"
	ProviderZhipu      ProviderType = "zhipu"
	ProviderQwen       ProviderType = "qwen"
	ProviderAzure      ProviderType = "azure"
	ProviderBedrock    ProviderType = "bedrock"
	ProviderQianfan    ProviderType = "qianfan"
	ProviderBailian    ProviderType = "bailian"
	ProviderVolcengine ProviderType = "volcengine"
	ProviderMistral    ProviderType = "mistral"
	ProviderCohere     ProviderType = "cohere"
	ProviderOllama     ProviderType = "ollama"
	ProviderYi         ProviderType = "yi"
	ProviderBaichuan   ProviderType = "baichuan"
	ProviderHunyuan    ProviderType = "hunyuan"
	ProviderVertexAI   ProviderType = "vertexai"
)

type Provider struct {
	ID        string         `json:"id"`
	OrgID     string         `json:"organization_id"`
	Name      string         `json:"name"`
	Type      ProviderType   `json:"type"`
	BaseURL   string         `json:"base_url"`
	Status    string         `json:"status"` // active, disabled, unhealthy
	HasAPIKey bool           `json:"has_api_key,omitempty"`
	Metadata  map[string]any `json:"metadata"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type ProviderCredential struct {
	ID              string    `json:"id"`
	ProviderID      string    `json:"provider_id"`
	CredentialType  string    `json:"credential_type"` // api_key
	EncryptedSecret []byte    `json:"-"`
	Status          string    `json:"status"` // active, disabled
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
