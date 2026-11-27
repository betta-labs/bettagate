package deepseek

import (
	"bufio"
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
	baseURL    string
	apiKey     string
	rotator    *provider.KeyRotator
	httpClient *http.Client
}

func NewClient(id, name, baseURL, apiKey string) *Client {
	if baseURL == "" {
		baseURL = "https://api.deepseek.com/v1"
	}
	return &Client{
		id:         id,
		name:       name,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		rotator:    provider.NewKeyRotator(apiKey),
		httpClient: provider.NewHTTPClient(120 * time.Second),
	}
}

// NewClientWithConfig builds a DeepSeek client from structured config and
// honors the injected http.Client.
func NewClientWithConfig(cfg provider.Config, httpClient *http.Client) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("deepseek: api_key is required")
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = provider.DefaultBaseURL(provider.ProviderTypeDeepSeek)
	}
	if baseURL == "" {
		baseURL = "https://api.deepseek.com/v1"
	}
	hc := httpClient
	if hc == nil {
		hc = provider.NewHTTPClient(120 * time.Second)
	}
	return &Client{
		id:         cfg.ID,
		name:       cfg.Name,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     cfg.APIKey,
		rotator:    provider.NewKeyRotator(cfg.APIKey),
		httpClient: hc,
	}, nil
}

func (c *Client) getAPIKey() string {
	if c.rotator != nil && c.rotator.Count() > 0 {
		return c.rotator.GetKey()
	}
	return c.apiKey
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeDeepSeek }

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:      true,
		Stream:    true,
		Tools:     true,
		JSONMode:  true,
		Reasoning: true,
	}
}

type deepseekChoiceDelta struct {
	Role             string `json:"role"`
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content"`
}

type deepseekChoice struct {
	Index   int `json:"index"`
	Message struct {
		Role             string `json:"role"`
		Content          string `json:"content"`
		ReasoningContent string `json:"reasoning_content"`
	} `json:"message"`
	Delta        deepseekChoiceDelta `json:"delta"`
	FinishReason string              `json:"finish_reason"`
}

type deepseekResponse struct {
	ID      string           `json:"id"`
	Model   string           `json:"model"`
	Choices []deepseekChoice `json:"choices"`
	Usage   provider.Usage   `json:"usage"`
	Error   *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error,omitempty"`
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	payload := map[string]any{
		"model":    model,
		"messages": req.Messages,
		"stream":   false,
	}
	if req.Temperature != nil {
		payload["temperature"] = *req.Temperature
	}
	if req.MaxTokens != nil {
		payload["max_tokens"] = *req.MaxTokens
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("deepseek: marshal request failed: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("deepseek: create request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.getAPIKey())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("deepseek: send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("deepseek: read response failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"deepseek_error",
			fmt.Sprintf("deepseek API error (%d): %s", resp.StatusCode, string(respBytes)),
			nil,
		)
	}

	var dsResp deepseekResponse
	if err := json.Unmarshal(respBytes, &dsResp); err != nil {
		return nil, fmt.Errorf("deepseek: unmarshal response failed: %w", err)
	}

	choices := make([]provider.Choice, len(dsResp.Choices))
	for i, ch := range dsResp.Choices {
		choices[i] = provider.Choice{
			Index: ch.Index,
			Message: provider.ChatMessage{
				Role:             ch.Message.Role,
				Content:          ch.Message.Content,
				ReasoningContent: ch.Message.ReasoningContent,
			},
			FinishReason: ch.FinishReason,
		}
	}

	return &provider.ChatResponse{
		ID:      dsResp.ID,
		Model:   dsResp.Model,
		Choices: choices,
		Usage:   dsResp.Usage,
	}, nil
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	payload := map[string]any{
		"model":    model,
		"messages": req.Messages,
		"stream":   true,
	}
	if req.Temperature != nil {
		payload["temperature"] = *req.Temperature
	}
	if req.MaxTokens != nil {
		payload["max_tokens"] = *req.MaxTokens
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("deepseek: marshal stream request failed: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("deepseek: create stream request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.getAPIKey())
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("deepseek: send stream request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"deepseek_stream_error",
			fmt.Sprintf("deepseek stream API error (%d): %s", resp.StatusCode, string(b)),
			nil,
		)
	}

	outChan := make(chan provider.StreamEvent, 100)

	go func() {
		defer resp.Body.Close()
		defer close(outChan)

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}

			dataStr := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if dataStr == "[DONE]" {
				return
			}

			var chunk deepseekResponse
			if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
				continue
			}

			event := provider.StreamEvent{
				ID:       chunk.ID,
				RawChunk: []byte(dataStr),
			}

			if len(chunk.Choices) > 0 {
				event.Content = chunk.Choices[0].Delta.Content
				event.ReasoningContent = chunk.Choices[0].Delta.ReasoningContent
				event.Role = chunk.Choices[0].Delta.Role
			}

			if chunk.Usage.TotalTokens > 0 {
				event.Usage = &chunk.Usage
			}

			select {
			case outChan <- event:
			case <-ctx.Done():
				return
			}
		}
	}()

	return outChan, nil
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, fmt.Errorf("deepseek: embeddings API not supported by DeepSeek")
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("deepseek: rerank not supported")
}
