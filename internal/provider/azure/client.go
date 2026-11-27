package azure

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
	apiVersion string
	httpClient *http.Client
}

const defaultAPIVersion = "2024-02-01"

// NewClient constructs an Azure client with legacy defaults (hardcoded
// api-version and a fresh HTTP client). Prefer NewClientWithConfig.
func NewClient(id, name, baseURL, apiKey string) *Client {
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	return &Client{
		id:         id,
		name:       name,
		baseURL:    baseURL,
		apiKey:     apiKey,
		apiVersion: defaultAPIVersion,
		httpClient: provider.NewHTTPClient(120 * time.Second),
	}
}

// NewClientWithConfig builds an Azure client from structured config. It reads
// api_version from metadata (falling back to the default), validates required
// fields, and honors the injected http.Client.
func NewClientWithConfig(cfg provider.Config, httpClient *http.Client) (*Client, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("azure: base_url is required")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("azure: api_key is required")
	}
	apiVersion := cfg.MetadataString(provider.MetadataAPIVersion)
	if apiVersion == "" {
		apiVersion = defaultAPIVersion
	}
	baseURL := cfg.BaseURL
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	hc := httpClient
	if hc == nil {
		hc = provider.NewHTTPClient(120 * time.Second)
	}
	return &Client{
		id:         cfg.ID,
		name:       cfg.Name,
		baseURL:    baseURL,
		apiKey:     cfg.APIKey,
		apiVersion: apiVersion,
		httpClient: hc,
	}, nil
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeAzure }

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:          true,
		Stream:        true,
		Tools:         true,
		Vision:        true,
		JSONMode:      true,
		Reasoning:     true,
		Embeddings:    true,
		Audio:         true,
		Images:        true,
		Transcription: true,
	}
}

type azureResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage provider.Usage `json:"usage"`
}

func (c *Client) getEndpoint(deploymentID, action string) string {
	// BaseURL format: https://{resource}.openai.azure.com/
	if strings.Contains(c.baseURL, "/deployments/") {
		return fmt.Sprintf("%s/%s?api-version=%s", strings.TrimSuffix(c.baseURL, "/"), action, c.apiVersion)
	}
	return fmt.Sprintf("%sopenai/deployments/%s/%s?api-version=%s", c.baseURL, deploymentID, action, c.apiVersion)
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	payload := map[string]any{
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
		return nil, fmt.Errorf("azure: marshal request failed: %w", err)
	}

	endpoint := c.getEndpoint(model, "chat/completions")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("azure: create request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-key", c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("azure: send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("azure: read response failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"azure_error",
			fmt.Sprintf("azure API error (%d): %s", resp.StatusCode, string(respBytes)),
			nil,
		)
	}

	var azResp azureResponse
	if err := json.Unmarshal(respBytes, &azResp); err != nil {
		return nil, fmt.Errorf("azure: unmarshal response failed: %w", err)
	}

	choices := make([]provider.Choice, len(azResp.Choices))
	for i, ch := range azResp.Choices {
		choices[i] = provider.Choice{
			Index: ch.Index,
			Message: provider.ChatMessage{
				Role:    ch.Message.Role,
				Content: ch.Message.Content,
			},
			FinishReason: ch.FinishReason,
		}
	}

	return &provider.ChatResponse{
		ID:      azResp.ID,
		Model:   azResp.Model,
		Choices: choices,
		Usage:   azResp.Usage,
	}, nil
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	payload := map[string]any{
		"messages":       req.Messages,
		"stream":         true,
		"stream_options": map[string]any{"include_usage": true},
	}
	if req.Temperature != nil {
		payload["temperature"] = *req.Temperature
	}
	if req.MaxTokens != nil {
		payload["max_tokens"] = *req.MaxTokens
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("azure: marshal stream request failed: %w", err)
	}

	endpoint := c.getEndpoint(model, "chat/completions")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("azure: create stream request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-key", c.apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("azure: send stream request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"azure_stream_error",
			fmt.Sprintf("azure stream API error (%d): %s", resp.StatusCode, string(b)),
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

			var chunk azureResponse
			if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
				continue
			}

			event := provider.StreamEvent{
				ID:       chunk.ID,
				RawChunk: []byte(dataStr),
			}

			if len(chunk.Choices) > 0 {
				event.Content = chunk.Choices[0].Delta.Content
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
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	payload := map[string]any{
		"input": req.Input,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("azure: marshal embedding request failed: %w", err)
	}

	endpoint := c.getEndpoint(model, "embeddings")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("azure: create embedding request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-key", c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("azure: send embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("azure: read embedding response failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"azure_embedding_error",
			fmt.Sprintf("azure embedding error (%d): %s", resp.StatusCode, string(respBytes)),
			nil,
		)
	}

	var embResp provider.EmbeddingResponse
	if err := json.Unmarshal(respBytes, &embResp); err != nil {
		return nil, fmt.Errorf("azure: unmarshal embedding response failed: %w", err)
	}

	return &embResp, nil
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("azure: rerank not supported")
}
