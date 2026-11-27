package provider

import (
	"context"
	"io"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type ProviderType string

const (
	ProviderTypeOpenAI     ProviderType = "openai"
	ProviderTypeAnthropic  ProviderType = "anthropic"
	ProviderTypeGemini     ProviderType = "gemini"
	ProviderTypeCompatible ProviderType = "openai-compatible"

	// Domestic LLMs & Cloud Providers
	ProviderTypeDeepSeek   ProviderType = "deepseek"
	ProviderTypeKimi       ProviderType = "kimi"
	ProviderTypeZhipu      ProviderType = "zhipu"
	ProviderTypeQwen       ProviderType = "qwen"
	ProviderTypeAzure      ProviderType = "azure"
	ProviderTypeBedrock    ProviderType = "bedrock"
	ProviderTypeQianfan    ProviderType = "qianfan"
	ProviderTypeBailian    ProviderType = "bailian"
	ProviderTypeVolcengine ProviderType = "volcengine"
	ProviderTypeMistral    ProviderType = "mistral"
	ProviderTypeCohere     ProviderType = "cohere"
	ProviderTypeOllama     ProviderType = "ollama"
	ProviderTypeYi         ProviderType = "yi"
	ProviderTypeBaichuan   ProviderType = "baichuan"
	ProviderTypeHunyuan    ProviderType = "hunyuan"
	ProviderTypeVertexAI   ProviderType = "vertexai"
)

type Usage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	TotalTokens         int `json:"total_tokens"`
	CachedInputTokens   int `json:"cached_input_tokens,omitempty"`
	CacheCreationTokens int `json:"cache_creation_tokens,omitempty"`
	ReasoningTokens     int `json:"reasoning_tokens,omitempty"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type ToolCall struct {
	Index    int          `json:"index,omitempty"`
	ID       string       `json:"id"`
	Type     string       `json:"type"` // "function"
	Function FunctionCall `json:"function"`
}

type FunctionDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type Tool struct {
	Type     string             `json:"type"` // "function"
	Function FunctionDefinition `json:"function"`
}

type ResponseFormat struct {
	Type       string         `json:"type"` // "json_object" or "json_schema"
	JSONSchema map[string]any `json:"json_schema,omitempty"`
}

type StreamEvent struct {
	ID               string                  `json:"id,omitempty"`
	Content          string                  `json:"content,omitempty"`
	ReasoningContent string                  `json:"reasoning_content,omitempty"` // DeepSeek-R1 thinking tokens
	Role             string                  `json:"role,omitempty"`
	FinishReason     string                  `json:"finish_reason,omitempty"`
	ToolCalls        []ToolCall              `json:"tool_calls,omitempty"`
	Err              *normalize.GatewayError `json:"error,omitempty"`
	Usage            *Usage                  `json:"usage,omitempty"` // Non-nil on stream finish or when usage chunk arrives
	RawChunk         []byte                  `json:"-"`               // Raw chunk bytes for passthrough
}

type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"` // "auto", "low", "high"
}

type ContentPart struct {
	Type     string    `json:"type"` // "text" or "image_url"
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

type ChatMessage struct {
	Role             string        `json:"role"`
	Content          string        `json:"content"`
	ReasoningContent string        `json:"reasoning_content,omitempty"` // DeepSeek-R1 CoT
	Parts            []ContentPart `json:"parts,omitempty"`             // Multimodal Vision parts
	ToolCalls        []ToolCall    `json:"tool_calls,omitempty"`        // Assistant tool calls
	ToolCallID       string        `json:"tool_call_id,omitempty"`      // Role == "tool" ID
	Name             string        `json:"name,omitempty"`
}

type ChatRequest struct {
	Model            string          `json:"model"`
	UpstreamModel    string          `json:"-"` // Resolved physical model ID
	Messages         []ChatMessage   `json:"messages"`
	Tools            []Tool          `json:"tools,omitempty"`
	ToolChoice       any             `json:"tool_choice,omitempty"`
	ResponseFormat   *ResponseFormat `json:"response_format,omitempty"`
	Stream           bool            `json:"stream,omitempty"`
	Temperature      *float64        `json:"temperature,omitempty"`
	TopP             *float64        `json:"top_p,omitempty"`
	TopK             *int            `json:"top_k,omitempty"`
	MaxTokens        *int            `json:"max_tokens,omitempty"`
	Stop             []string        `json:"stop,omitempty"`
	Seed             *int            `json:"seed,omitempty"`
	N                *int            `json:"n,omitempty"`
	PresencePenalty  *float64        `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64        `json:"frequency_penalty,omitempty"`
	User             string          `json:"user,omitempty"`
	RawPayload       []byte          `json:"-"` // Passthrough raw request payload
}

type Choice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type ChatResponse struct {
	ID      string   `json:"id"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type EmbeddingRequest struct {
	Model          string   `json:"model"`
	UpstreamModel  string   `json:"-"` // Resolved physical model ID
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format,omitempty"`
}

type EmbeddingData struct {
	Object    string    `json:"object"` // "embedding"
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

type EmbeddingResponse struct {
	Object string          `json:"object"` // "list"
	Data   []EmbeddingData `json:"data"`
	Model  string          `json:"model"`
	Usage  Usage           `json:"usage"`
}

type RerankRequest struct {
	Model         string   `json:"model"`
	UpstreamModel string   `json:"-"` // Resolved physical model ID
	Query         string   `json:"query"`
	Documents     []string `json:"documents"`
	TopN          int      `json:"top_n,omitempty"`
}

type RerankResult struct {
	Index          int     `json:"index"`
	RelevanceScore float64 `json:"relevance_score"`
}

type RerankResponse struct {
	Model string         `json:"model"`
	Data  []RerankResult `json:"data"`
	Usage Usage          `json:"usage"`
}

type AudioTranscriptionRequest struct {
	Model         string   `json:"model"`
	UpstreamModel string   `json:"-"`
	FileBytes     []byte   `json:"-"`
	FileName      string   `json:"-"`
	Language      string   `json:"language,omitempty"`
	Prompt        string   `json:"prompt,omitempty"`
	Temperature   *float64 `json:"temperature,omitempty"`
}

type AudioTranscriptionResponse struct {
	Text string `json:"text"`
}

// --- Optional media capabilities (implemented by capable adapters only) ---

type ImageGenerationRequest struct {
	Model          string `json:"model"`
	UpstreamModel  string `json:"-"`
	Prompt         string `json:"prompt"`
	Size           string `json:"size,omitempty"`
	Quality        string `json:"quality,omitempty"`
	N              int    `json:"n,omitempty"`
	ResponseFormat string `json:"response_format,omitempty"`
}

type ImageData struct {
	URL     string `json:"url,omitempty"`
	B64JSON string `json:"b64_json,omitempty"`
}

type ImageGenerationResponse struct {
	Created int64       `json:"created"`
	Data    []ImageData `json:"data"`
}

type SpeechRequest struct {
	Model          string   `json:"model"`
	UpstreamModel  string   `json:"-"`
	Input          string   `json:"input"`
	Voice          string   `json:"voice"`
	ResponseFormat string   `json:"response_format,omitempty"`
	Speed          *float64 `json:"speed,omitempty"`
}

type SpeechResponse struct {
	Audio       []byte
	ContentType string
}

type ImageProvider interface {
	Provider
	ImageGeneration(ctx context.Context, req *ImageGenerationRequest) (*ImageGenerationResponse, error)
}

type AudioProvider interface {
	Provider
	Speech(ctx context.Context, req *SpeechRequest) (*SpeechResponse, error)
	Transcription(ctx context.Context, req *AudioTranscriptionRequest) (*AudioTranscriptionResponse, error)
}

// RawRequest is a native (non-OpenAI) protocol body proxied transparently.
type RawRequest struct {
	Model         string
	UpstreamModel string
	Body          []byte
}

// RawResponse is an upstream raw response (JSON or SSE stream) for passthrough.
type RawResponse struct {
	Body        io.ReadCloser
	ContentType string
	StatusCode  int
}

// RawMessagesProvider proxies native Anthropic Messages API calls
// (/v1/messages and /v1/messages/count_tokens) without schema translation.
type RawMessagesProvider interface {
	Provider
	RawMessages(ctx context.Context, req *RawRequest, path string) (*RawResponse, error)
}

// RawResponsesProvider proxies native OpenAI Responses API calls
// (/v1/responses) without schema translation.
type RawResponsesProvider interface {
	Provider
	RawResponses(ctx context.Context, req *RawRequest) (*RawResponse, error)
}

// DiscoveredModel represents a live model descriptor returned by an upstream
// provider's model listing endpoint (e.g. GET /v1/models).
type DiscoveredModel struct {
	ID                string  `json:"id"`
	DisplayName       string  `json:"display_name,omitempty"`
	OwnedBy           string  `json:"owned_by,omitempty"`
	Created           int64   `json:"created,omitempty"`
	ContextWindow     int     `json:"context_window,omitempty"`
	InputPrice        float64 `json:"input_price,omitempty"`
	OutputPrice       float64 `json:"output_price,omitempty"`
	AlreadyRegistered bool    `json:"already_registered,omitempty"`
}

// ModelDiscoveryProvider is an optional interface implemented by adapters that
// support querying live model catalogs from upstream APIs.
type ModelDiscoveryProvider interface {
	Provider
	ListModels(ctx context.Context) ([]DiscoveredModel, error)
}

type Capabilities struct {
	Chat             bool `json:"chat"`
	Stream           bool `json:"stream"`
	Tools            bool `json:"tools"`
	Vision           bool `json:"vision"`
	JSONMode         bool `json:"json_mode"`
	Reasoning        bool `json:"reasoning"`
	Embeddings       bool `json:"embeddings"`
	Audio            bool `json:"audio"`
	Images           bool `json:"images"`
	Transcription    bool `json:"transcription"`
	Rerank           bool `json:"rerank"`
	MaxContextTokens int  `json:"max_context_tokens,omitempty"`
}

type Provider interface {
	ID() string
	Name() string
	Type() ProviderType
	Capabilities() Capabilities
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	ChatStream(ctx context.Context, req *ChatRequest) (<-chan StreamEvent, error)
	Embeddings(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error)
	Rerank(ctx context.Context, req *RerankRequest) (*RerankResponse, error)
}
