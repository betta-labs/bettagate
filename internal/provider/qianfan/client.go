package qianfan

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
	apiKey     string // AccessToken or API_Key:Secret_Key
	httpClient *http.Client
}

func NewClient(id, name, baseURL, apiKey string) *Client {
	if baseURL == "" {
		baseURL = "https://aip.baidubce.com"
	}
	return &Client{
		id:         id,
		name:       name,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: provider.NewHTTPClient(120 * time.Second),
	}
}

// NewClientWithConfig builds a Qianfan client from structured config and
// honors the injected http.Client. The credential is an access token or
// API_Key:Secret_Key pair.
func NewClientWithConfig(cfg provider.Config, httpClient *http.Client) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("qianfan: api_key (access token or API_Key:Secret_Key) is required")
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://aip.baidubce.com"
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
		httpClient: hc,
	}, nil
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeQianfan }

type qianfanMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type qianfanResponse struct {
	ID               string `json:"id"`
	Result           string `json:"result"`
	IsEnd            bool   `json:"is_end"`
	NeedClearHistory bool   `json:"need_clear_history"`
	Usage            struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	ErrorCode int    `json:"error_code"`
	ErrorMsg  string `json:"error_msg"`
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	qMessages := make([]qianfanMessage, len(req.Messages))
	for i, m := range req.Messages {
		qMessages[i] = qianfanMessage{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	payload := map[string]any{
		"messages": qMessages,
		"stream":   false,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("qianfan: marshal request failed: %w", err)
	}

	url := fmt.Sprintf("%s/rpc/2.0/ai_custom/v1/wenxinworkshop/chat/%s?access_token=%s", c.baseURL, model, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("qianfan: create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("qianfan: send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("qianfan: read response failed: %w", err)
	}

	var qResp qianfanResponse
	if err := json.Unmarshal(respBytes, &qResp); err != nil {
		return nil, fmt.Errorf("qianfan: unmarshal response failed: %w", err)
	}

	if qResp.ErrorCode != 0 || resp.StatusCode >= 400 {
		msg := qResp.ErrorMsg
		if msg == "" {
			msg = string(respBytes)
		}
		return nil, normalize.NewGatewayError(
			http.StatusBadRequest,
			"upstream_error",
			"qianfan_error",
			fmt.Sprintf("qianfan API error (%d): %s", qResp.ErrorCode, msg),
			nil,
		)
	}

	return &provider.ChatResponse{
		ID:    qResp.ID,
		Model: model,
		Choices: []provider.Choice{
			{
				Index: 0,
				Message: provider.ChatMessage{
					Role:    "assistant",
					Content: qResp.Result,
				},
				FinishReason: "stop",
			},
		},
		Usage: provider.Usage{
			PromptTokens:     qResp.Usage.PromptTokens,
			CompletionTokens: qResp.Usage.CompletionTokens,
			TotalTokens:      qResp.Usage.TotalTokens,
		},
	}, nil
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	qMessages := make([]qianfanMessage, len(req.Messages))
	for i, m := range req.Messages {
		qMessages[i] = qianfanMessage{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	payload := map[string]any{
		"messages": qMessages,
		"stream":   true,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("qianfan: marshal stream request failed: %w", err)
	}

	url := fmt.Sprintf("%s/rpc/2.0/ai_custom/v1/wenxinworkshop/chat/%s?access_token=%s", c.baseURL, model, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("qianfan: create stream request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("qianfan: send stream request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return nil, normalize.NewGatewayError(
			resp.StatusCode,
			"upstream_error",
			"qianfan_stream_error",
			fmt.Sprintf("qianfan stream error (%d): %s", resp.StatusCode, string(b)),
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
			var chunk qianfanResponse
			if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
				continue
			}

			event := provider.StreamEvent{
				ID:       chunk.ID,
				Content:  chunk.Result,
				Role:     "assistant",
				RawChunk: []byte(dataStr),
			}

			if chunk.Usage.TotalTokens > 0 {
				event.Usage = &provider.Usage{
					PromptTokens:     chunk.Usage.PromptTokens,
					CompletionTokens: chunk.Usage.CompletionTokens,
					TotalTokens:      chunk.Usage.TotalTokens,
				}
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

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:   true,
		Stream: true,
	}
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, fmt.Errorf("qianfan: embeddings API not configured")
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("qianfan: rerank not supported")
}
