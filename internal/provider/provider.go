package provider

import (
	"context"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type ProviderType string

const (
	ProviderTypeOpenAI     ProviderType = "openai"
	ProviderTypeAnthropic  ProviderType = "anthropic"
	ProviderTypeGemini     ProviderType = "gemini"
	ProviderTypeCompatible ProviderType = "openai-compatible"
)

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type StreamEvent struct {
	ID       string                 `json:"id,omitempty"`
	Content  string                 `json:"content,omitempty"`
	Role     string                 `json:"role,omitempty"`
	Err      *normalize.GatewayError `json:"error,omitempty"`
	Usage    *Usage                 `json:"usage,omitempty"` // Non-nil on stream finish or when usage chunk arrives
	RawChunk []byte                 `json:"-"`               // Raw chunk bytes for passthrough
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model         string        `json:"model"`
	UpstreamModel string        `json:"-"` // Resolved physical model ID
	Messages      []ChatMessage `json:"messages"`
	Stream        bool          `json:"stream,omitempty"`
	Temperature   *float64      `json:"temperature,omitempty"`
	TopP          *float64      `json:"top_p,omitempty"`
	MaxTokens     *int          `json:"max_tokens,omitempty"`
	RawPayload    []byte        `json:"-"` // Passthrough raw request payload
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

type Provider interface {
	ID() string
	Name() string
	Type() ProviderType
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	ChatStream(ctx context.Context, req *ChatRequest) (<-chan StreamEvent, error)
	Embeddings(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error)
}
