package bailian

import (
	"context"
	"fmt"
	"strings"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/openai"
)

// Client wraps OpenAI client targeting DashScope compatible-mode endpoint
type Client struct {
	*openai.Client
	id      string
	name    string
	baseURL string
}

func NewClient(id, name, baseURL, apiKey string) *Client {
	if baseURL == "" {
		baseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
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
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeBailian }

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	resp, err := c.Client.Chat(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("bailian: %w", err)
	}
	return resp, nil
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("bailian: rerank not supported")
}
