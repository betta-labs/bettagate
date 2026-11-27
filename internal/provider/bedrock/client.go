package bedrock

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
	id           string
	name         string
	region       string
	baseURL      string
	accessKey    string
	secretKey    string
	sessionToken string
	httpClient   *http.Client
}

func NewClient(id, name, region, apiKey string) *Client {
	baseURL := ""
	if strings.HasPrefix(region, "http://") || strings.HasPrefix(region, "https://") {
		baseURL = strings.TrimSuffix(region, "/")
		region = "us-east-1"
	}
	if region == "" {
		region = "us-east-1"
	}
	parts := strings.Split(apiKey, ":")
	ak := apiKey
	sk := ""
	if len(parts) >= 2 {
		ak = parts[0]
		sk = parts[1]
	}
	sessionToken := ""
	if len(parts) >= 3 {
		sessionToken = strings.Join(parts[2:], ":")
	}
	return &Client{
		id:           id,
		name:         name,
		region:       region,
		baseURL:      baseURL,
		accessKey:    ak,
		secretKey:    sk,
		sessionToken: sessionToken,
		httpClient:   provider.NewHTTPClient(120 * time.Second),
	}
}

// NewClientWithConfig builds a Bedrock client from structured config. The
// region is taken from metadata["region"] when present (preferred), falling
// back to the legacy convention where base_url carries the region. Credentials
// are accessKey:secretKey[:sessionToken]; misconfiguration fails fast here.
func NewClientWithConfig(cfg provider.Config, httpClient *http.Client) (*Client, error) {
	region := cfg.MetadataString(provider.MetadataRegion)
	baseURL := ""
	legacy := cfg.BaseURL
	if strings.HasPrefix(legacy, "http://") || strings.HasPrefix(legacy, "https://") {
		// A custom endpoint (gateway mocks / private deployments) — the region
		// must come from metadata, otherwise default to us-east-1.
		baseURL = strings.TrimSuffix(legacy, "/")
		if region == "" {
			region = "us-east-1"
		}
	} else if region == "" {
		// Legacy convention: base_url carries the region.
		region = legacy
	}
	if region == "" {
		region = "us-east-1"
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("bedrock: api_key (accessKey:secretKey[:sessionToken]) is required")
	}
	parts := strings.Split(cfg.APIKey, ":")
	if len(parts) < 2 {
		return nil, fmt.Errorf("bedrock: api_key must be accessKey:secretKey[:sessionToken]")
	}
	ak, sk := parts[0], parts[1]
	sessionToken := ""
	if len(parts) >= 3 {
		sessionToken = strings.Join(parts[2:], ":")
	}
	hc := httpClient
	if hc == nil {
		hc = provider.NewHTTPClient(120 * time.Second)
	}

	return &Client{
		id:           cfg.ID,
		name:         cfg.Name,
		region:       region,
		baseURL:      baseURL,
		accessKey:    ak,
		secretKey:    sk,
		sessionToken: sessionToken,
		httpClient:   hc,
	}, nil
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeBedrock }

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:   true,
		Stream: true,
		// Bedrock Converse API supports tools and vision, but our current
		// implementation only maps text content in buildConversePayload.
		Tools:  false,
		Vision: false,
	}
}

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

func (c *Client) buildConversePayload(req *provider.ChatRequest) ([]byte, error) {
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

	payload := bedrockConverseRequest{Messages: bedrockMessages}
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
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("bedrock: marshal request failed: %w", err)
	}
	return payloadBytes, nil
}

// authorize signs the request with AWS SigV4 when credentials include a secret
// key; otherwise falls back to a Bearer token (custom/mock endpoints).
func (c *Client) authorize(req *http.Request, body []byte) error {
	if c.secretKey == "" {
		req.Header.Set("Authorization", "Bearer "+c.accessKey)
		return nil
	}
	return signRequest(req, body, c.region, c.accessKey, c.secretKey, c.sessionToken, time.Now())
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	modelID := req.UpstreamModel
	if modelID == "" {
		modelID = req.Model
	}

	bodyBytes, err := c.buildConversePayload(req)
	if err != nil {
		return nil, err
	}

	endpoint := c.endpoint(modelID, "converse")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("bedrock: create request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if err := c.authorize(httpReq, bodyBytes); err != nil {
		return nil, err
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

func (c *Client) endpoint(modelID, action string) string {
	if c.baseURL != "" {
		return fmt.Sprintf("%s/model/%s/%s", c.baseURL, modelID, action)
	}
	return fmt.Sprintf("https://bedrock-runtime.%s.amazonaws.com/model/%s/%s", c.region, modelID, action)
}

type bedStreamEvent struct {
	Type  string `json:"type"`
	Start *struct {
		ToolUse *struct {
			ToolUseID string `json:"toolUseId"`
			Name      string `json:"name"`
		} `json:"toolUse"`
	} `json:"start,omitempty"`
	Delta *struct {
		Text    string `json:"text,omitempty"`
		ToolUse *struct {
			ToolUseID string `json:"toolUseId"`
			Input     any    `json:"input,omitempty"`
		} `json:"toolUse,omitempty"`
	} `json:"delta,omitempty"`
	StopReason string `json:"stopReason,omitempty"`
	Usage      *struct {
		InputTokens  int `json:"inputTokens"`
		OutputTokens int `json:"outputTokens"`
		TotalTokens  int `json:"totalTokens"`
	} `json:"usage,omitempty"`
	Message string `json:"message,omitempty"`
}

// ChatStream implements the Bedrock ConverseStream API: a real SSE stream of
// text/tool-use deltas, finish reason and final usage metadata.
func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	modelID := req.UpstreamModel
	if modelID == "" {
		modelID = req.Model
	}

	bodyBytes, err := c.buildConversePayload(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.endpoint(modelID, "converse-stream"), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("bedrock: create stream request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/vnd.amazon.eventstream")
	if err := c.authorize(httpReq, bodyBytes); err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("bedrock: stream request failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return nil, normalize.NewGatewayError(
			resp.StatusCode, "upstream_error", "bedrock_stream_error",
			fmt.Sprintf("bedrock stream API error (%d): %s", resp.StatusCode, string(b)), nil,
		)
	}

	outChan := make(chan provider.StreamEvent, 64)
	go func() {
		defer close(outChan)
		defer resp.Body.Close()

		var toolID, toolName string
		var toolInput any

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			line = strings.TrimPrefix(line, "data:")
			line = strings.TrimSpace(line)
			if line == "" || !strings.HasPrefix(line, "{") {
				continue
			}

			var ev bedStreamEvent
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				continue
			}

			switch ev.Type {
			case "contentBlockStart":
				if ev.Start != nil && ev.Start.ToolUse != nil {
					toolID = ev.Start.ToolUse.ToolUseID
					toolName = ev.Start.ToolUse.Name
					toolInput = nil
				}

			case "contentBlockDelta":
				if ev.Delta == nil {
					continue
				}
				if ev.Delta.Text != "" {
					select {
					case outChan <- provider.StreamEvent{Content: ev.Delta.Text, Role: "assistant"}:
					case <-ctx.Done():
						return
					}
				}
				if ev.Delta.ToolUse != nil {
					toolID = ev.Delta.ToolUse.ToolUseID
					toolInput = ev.Delta.ToolUse.Input
				}

			case "contentBlockStop":
				if toolID == "" {
					continue
				}
				args := ""
				if toolInput != nil {
					if b, mErr := json.Marshal(toolInput); mErr == nil {
						args = string(b)
					}
				}
				select {
				case outChan <- provider.StreamEvent{ToolCalls: []provider.ToolCall{{
					ID:       toolID,
					Type:     "function",
					Function: provider.FunctionCall{Name: toolName, Arguments: args},
				}}}:
				case <-ctx.Done():
					return
				}
				toolID = ""
				toolName = ""
				toolInput = nil

			case "messageStop":
				if ev.StopReason != "" {
					select {
					case outChan <- provider.StreamEvent{FinishReason: mapBedrockStopReason(ev.StopReason)}:
					case <-ctx.Done():
						return
					}
				}

			case "metadata":
				if ev.Usage != nil {
					u := provider.Usage{
						PromptTokens:     ev.Usage.InputTokens,
						CompletionTokens: ev.Usage.OutputTokens,
						TotalTokens:      ev.Usage.TotalTokens,
					}
					select {
					case outChan <- provider.StreamEvent{Usage: &u}:
					case <-ctx.Done():
						return
					}
				}

			default:
				if isBedrockStreamError(ev.Type) {
					msg := ev.Message
					if msg == "" {
						msg = ev.Type
					}
					select {
					case outChan <- provider.StreamEvent{Err: normalize.NewGatewayError(
						http.StatusBadGateway, "api_error", "bedrock_stream_error", msg, nil)}:
					default:
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			select {
			case outChan <- provider.StreamEvent{Err: normalize.NewGatewayError(
				http.StatusBadGateway, "api_error", "bedrock_stream_read_error", "error reading bedrock stream", err)}:
			default:
			}
		}
	}()
	return outChan, nil
}

func mapBedrockStopReason(reason string) string {
	switch reason {
	case "tool_use":
		return "tool_calls"
	case "max_tokens":
		return "length"
	case "end_turn", "stop_sequence", "":
		return "stop"
	default:
		return reason
	}
}

func isBedrockStreamError(eventType string) bool {
	switch eventType {
	case "internalServerException", "modelStreamErrorException", "throttlingException",
		"validationException", "serviceError", "serviceUnavailableException", "modelTimeoutException":
		return true
	}
	return false
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, fmt.Errorf("bedrock: embeddings API not configured")
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("bedrock: rerank not supported")
}
