package bedrock

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

type Client struct {
	id         string
	name       string
	region     string
	baseURL    string
	accessKey  string
	secretKey  string
	httpClient *http.Client
}

func NewClient(id, name, region, apiKey string) *Client {
	baseURL := ""
	if strings.HasPrefix(region, "http://") || strings.HasPrefix(region, "https://") {
		// The provider entry may pass a custom endpoint instead of a region
		// (used for gateway mocks / private deployments).
		baseURL = strings.TrimSuffix(region, "/")
		region = "us-east-1"
	}
	if region == "" {
		region = "us-east-1"
	}
	parts := strings.Split(apiKey, ":")
	ak := apiKey
	sk := ""
	if len(parts) == 2 {
		ak = parts[0]
		sk = parts[1]
	}

	return &Client{
		id:        id,
		name:      name,
		region:    region,
		baseURL:   baseURL,
		accessKey: ak,
		secretKey: sk,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeBedrock }

type bedrockConverseRequest struct {
	Messages []map[string]any `json:"messages"`
	Config   map[string]any   `json:"inferenceConfig,omitempty"`
}

type bedrockConverseResponse struct {
	Output struct {
		Message struct {
			Role    string `json:"role"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	} `json:"output"`
	Usage struct {
		InputTokens  int `json:"inputTokens"`
		OutputTokens int `json:"outputTokens"`
		TotalTokens  int `json:"totalTokens"`
	} `json:"usage"`
	StopReason string `json:"stopReason"`
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	modelID := req.UpstreamModel
	if modelID == "" {
		modelID = req.Model
	}

	bedrockMessages := make([]map[string]any, len(req.Messages))
	for i, m := range req.Messages {
		role := m.Role
		if role == "system" {
			role = "user"
		}
		bedrockMessages[i] = map[string]any{
			"role": role,
			"content": []map[string]any{
				{"text": m.Content},
			},
		}
	}

	payload := bedrockConverseRequest{
		Messages: bedrockMessages,
	}

	if req.Temperature != nil || req.MaxTokens != nil {
		conf := make(map[string]any)
		if req.Temperature != nil {
			conf["temperature"] = *req.Temperature
		}
		if req.MaxTokens != nil {
			conf["maxTokens"] = *req.MaxTokens
		}
		payload.Config = conf
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("bedrock: marshal request failed: %w", err)
	}

	endpoint := c.endpoint(modelID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("bedrock: create request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.secretKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.accessKey)
	} else {
		httpReq.Header.Set("Authorization", "Bearer "+c.accessKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("bedrock: send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("bedrock: read response failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"bedrock_error",
			fmt.Sprintf("bedrock API error (%d): %s", resp.StatusCode, string(respBytes)),
			nil,
		)
	}

	var bResp bedrockConverseResponse
	if err := json.Unmarshal(respBytes, &bResp); err != nil {
		return nil, fmt.Errorf("bedrock: unmarshal response failed: %w", err)
	}

	text := ""
	if len(bResp.Output.Message.Content) > 0 {
		text = bResp.Output.Message.Content[0].Text
	}

	return &provider.ChatResponse{
		ID:    fmt.Sprintf("bedrock-%d", time.Now().UnixNano()),
		Model: modelID,
		Choices: []provider.Choice{
			{
				Index: 0,
				Message: provider.ChatMessage{
					Role:    bResp.Output.Message.Role,
					Content: text,
				},
				FinishReason: bResp.StopReason,
			},
		},
		Usage: provider.Usage{
			PromptTokens:     bResp.Usage.InputTokens,
			CompletionTokens: bResp.Usage.OutputTokens,
			TotalTokens:      bResp.Usage.TotalTokens,
		},
	}, nil
}

func (c *Client) endpoint(modelID string) string {
	if c.baseURL != "" {
		return fmt.Sprintf("%s/model/%s/converse", c.baseURL, modelID)
	}
	return fmt.Sprintf("https://bedrock-runtime.%s.amazonaws.com/model/%s/converse", c.region, modelID)
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	// Fallback to non-streaming response wrapped in stream event channel
	outChan := make(chan provider.StreamEvent, 2)
	go func() {
		defer close(outChan)
		resp, err := c.Chat(ctx, req)
		if err != nil {
			if gErr, ok := err.(*normalize.GatewayError); ok {
				outChan <- provider.StreamEvent{Err: gErr}
			} else {
				outChan <- provider.StreamEvent{Err: normalize.NewGatewayError(500, "server_error", "stream_failed", err.Error(), nil)}
			}
			return
		}
		if len(resp.Choices) > 0 {
			outChan <- provider.StreamEvent{
				ID:      resp.ID,
				Role:    resp.Choices[0].Message.Role,
				Content: resp.Choices[0].Message.Content,
				Usage:   &resp.Usage,
			}
		}
	}()
	return outChan, nil
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, fmt.Errorf("bedrock: embeddings API not configured")
}
