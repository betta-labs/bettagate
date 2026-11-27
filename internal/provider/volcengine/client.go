package volcengine

import (
	"context"
	"fmt"
	"strings"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/openai"
)

// Client wraps OpenAI client for Volcengine Ark (Doubao) API
type Client struct {
	*openai.Client
	id      string
	name    string
	baseURL string
}

func NewClient(id, name, baseURL, apiKey string) *Client {
	if baseURL == "" {
		baseURL = "https://ark.cn-beijing.volces.com/api/v3"
	}
	return &Client{
		Client:  openai.NewClient(id, name, strings.TrimSuffix(baseURL, "/"), apiKey, nil),
		id:      id,
		name:    name,
		baseURL: baseURL,
	}
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeVolcengine }

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	resp, err := c.Client.Chat(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("volcengine: %w", err)
	}
	return resp, nil
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("volcengine: rerank not supported")
}
