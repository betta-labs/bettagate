package mock

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

// Provider is an in-process adapter for local development without upstream keys.
type Provider struct {
	id   string
	name string
}

func New(name string) *Provider {
	if name == "" {
		name = "mock"
	}
	return &Provider{id: "mock-id", name: name}
}

func (p *Provider) ID() string                  { return p.id }
func (p *Provider) Name() string                { return p.name }
func (p *Provider) Type() provider.ProviderType { return provider.ProviderTypeOpenAI }

func (p *Provider) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:       true,
		Stream:     true,
		Embeddings: true,
		Rerank:     true,
	}
}

func (p *Provider) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("mock: nil rerank request")
	}
	results := make([]provider.RerankResult, len(req.Documents))
	for i := range req.Documents {
		results[i] = provider.RerankResult{
			Index:          i,
			RelevanceScore: 1.0 - float64(i)*0.1,
		}
	}
	return &provider.RerankResponse{
		Model: req.Model,
		Data:  results,
		Usage: provider.Usage{
			PromptTokens: 10,
			TotalTokens:  10,
		},
	}, nil
}

func (p *Provider) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("mock: nil request")
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	var lastUser string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			lastUser = req.Messages[i].Content
			break
		}
	}
	if lastUser == "" {
		lastUser = "(empty)"
	}

	content := fmt.Sprintf("mock reply from %s model=%s: %s", p.name, req.Model, truncate(lastUser, 200))
	promptTok := roughTokens(req.Messages)
	compTok := roughTokensText(content)

	return &provider.ChatResponse{
		ID:    "chatcmpl-mock-" + uuid.NewString(),
		Model: req.Model,
		Choices: []provider.Choice{
			{
				Index: 0,
				Message: provider.ChatMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: "stop",
			},
		},
		Usage: provider.Usage{
			PromptTokens:     promptTok,
			CompletionTokens: compTok,
			TotalTokens:      promptTok + compTok,
		},
	}, nil
}

func (p *Provider) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	ch := make(chan provider.StreamEvent, 100)
	go func() {
		defer close(ch)
		resp, err := p.Chat(ctx, req)
		if err != nil {
			gwErr := normalize.ErrInternalServer.WithCause(err)
			ch <- provider.StreamEvent{Err: gwErr}
			return
		}

		if len(resp.Choices) > 0 {
			content := resp.Choices[0].Message.Content
			parts := strings.Fields(content)
			for i, w := range parts {
				select {
				case <-ctx.Done():
					gwErr := normalize.ErrInternalServer.WithCause(ctx.Err())
					ch <- provider.StreamEvent{Err: gwErr}
					return
				case <-time.After(15 * time.Millisecond):
				}
				delta := w
				if i < len(parts)-1 {
					delta += " "
				}
				ch <- provider.StreamEvent{Content: delta, Role: "assistant"}
			}
		}

		u := resp.Usage
		ch <- provider.StreamEvent{Usage: &u}
	}()
	return ch, nil
}

func (p *Provider) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("mock: nil request")
	}

	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	dataItems := make([]provider.EmbeddingData, len(req.Input))
	totalTokens := 0

	for i, txt := range req.Input {
		vec := make([]float64, 1536)
		for j := 0; j < 1536; j++ {
			vec[j] = float64(j%100) / 1000.0
		}

		dataItems[i] = provider.EmbeddingData{
			Object:    "embedding",
			Embedding: vec,
			Index:     i,
		}
		totalTokens += roughTokensText(txt)
	}

	return &provider.EmbeddingResponse{
		Object: "list",
		Data:   dataItems,
		Model:  model,
		Usage: provider.Usage{
			PromptTokens: totalTokens,
			TotalTokens:  totalTokens,
		},
	}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func roughTokens(msgs []provider.ChatMessage) int {
	n := 0
	for _, m := range msgs {
		n += roughTokensText(m.Content) + 4
	}
	return n
}

func roughTokensText(s string) int {
	if s == "" {
		return 0
	}
	return max(1, len([]rune(s))/4)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
