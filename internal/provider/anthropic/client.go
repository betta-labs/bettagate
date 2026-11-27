package anthropic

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

const defaultBaseURL = "https://api.anthropic.com"
const anthropicVersion = "2023-06-01"

type Client struct {
	id         string
	name       string
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewClient(id, name, baseURL, apiKey string, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = provider.GetSharedHTTPClient()
	}
	return &Client{
		id:         id,
		name:       name,
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeAnthropic }

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:     true,
		Stream:   true,
		Tools:    true,
		Vision:   true,
		JSONMode: false, // Anthropic doesn't have a formal "json_mode" flag like OpenAI, though it supports tool use for structured data
	}
}

// --- Anthropic request/response types ---

type anthropicContentPart struct {
	Type      string                `json:"type"`
	Text      string                `json:"text,omitempty"`
	Source    *anthropicImageSource `json:"source,omitempty"`
	ID        string                `json:"id,omitempty"`
	Name      string                `json:"name,omitempty"`
	Input     any                   `json:"input,omitempty"`
	ToolUseID string                `json:"tool_use_id,omitempty"`
	Content   any                   `json:"content,omitempty"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`       // "base64"
	MediaType string `json:"media_type"` // "image/png", "image/jpeg"
	Data      string `json:"data"`
}

type anthropicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"input_schema"`
}

type anthropicMessage struct {
	Role    string                 `json:"role"`
	Content []anthropicContentPart `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	Messages  []anthropicMessage `json:"messages"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
	Stream    bool               `json:"stream,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type anthropicResponse struct {
	ID         string                 `json:"id"`
	Model      string                 `json:"model"`
	Content    []anthropicContentPart `json:"content"`
	StopReason string                 `json:"stop_reason,omitempty"`
	Usage      anthropicUsage         `json:"usage"`
	Error      *anthropicError        `json:"error,omitempty"`
}

type anthropicError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func transformRequest(req *provider.ChatRequest) anthropicRequest {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	maxTokens := 4096
	if req.MaxTokens != nil {
		maxTokens = *req.MaxTokens
	}

	var system string
	var msgs []anthropicMessage
	var pendingToolResults []anthropicContentPart

	flushToolResults := func() {
		if len(pendingToolResults) > 0 {
			msgs = append(msgs, anthropicMessage{Role: "user", Content: pendingToolResults})
			pendingToolResults = nil
		}
	}

	for _, m := range req.Messages {
		if m.Role == "system" {
			system = m.Content
			continue
		}

		// Tool results become Anthropic tool_result blocks inside a user turn.
		if m.Role == "tool" {
			pendingToolResults = append(pendingToolResults, anthropicContentPart{
				Type:      "tool_result",
				ToolUseID: m.ToolCallID,
				Content:   m.Content,
			})
			continue
		}
		flushToolResults()

		var parts []anthropicContentPart

		// Process Vision Parts if available
		if len(m.Parts) > 0 {
			for _, p := range m.Parts {
				if p.Type == "text" && p.Text != "" {
					parts = append(parts, anthropicContentPart{Type: "text", Text: p.Text})
				} else if p.Type == "image_url" && p.ImageURL != nil {
					url := p.ImageURL.URL
					if strings.HasPrefix(url, "data:") {
						// Format: data:image/png;base64,iVBORw...
						idx := strings.Index(url, ";base64,")
						if idx > 0 {
							mediaType := strings.TrimPrefix(url[:idx], "data:")
							base64Data := url[idx+8:]
							parts = append(parts, anthropicContentPart{
								Type: "image",
								Source: &anthropicImageSource{
									Type:      "base64",
									MediaType: mediaType,
									Data:      base64Data,
								},
							})
						}
					}
				}
			}
		}

		// Assistant tool calls become tool_use content blocks (multi-turn tool use).
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			if m.Content != "" {
				parts = append(parts, anthropicContentPart{Type: "text", Text: m.Content})
			}
			for _, tc := range m.ToolCalls {
				var input map[string]any
				if tc.Function.Arguments != "" {
					if err := json.Unmarshal([]byte(tc.Function.Arguments), &input); err != nil {
						input = map[string]any{}
					}
				} else {
					input = map[string]any{}
				}
				parts = append(parts, anthropicContentPart{
					Type:  "tool_use",
					ID:    tc.ID,
					Name:  tc.Function.Name,
					Input: input,
				})
			}
		}

		if len(parts) == 0 && m.Content != "" {
			parts = append(parts, anthropicContentPart{Type: "text", Text: m.Content})
		}

		msgs = append(msgs, anthropicMessage{
			Role:    m.Role,
			Content: parts,
		})
	}
	flushToolResults()

	var anthTools []anthropicTool
	for _, t := range req.Tools {
		if t.Type == "function" {
			params := t.Function.Parameters
			if params == nil {
				params = map[string]any{"type": "object", "properties": map[string]any{}}
			}
			anthTools = append(anthTools, anthropicTool{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				InputSchema: params,
			})
		}
	}

	return anthropicRequest{
		Model:     model,
		Messages:  msgs,
		MaxTokens: maxTokens,
		System:    system,
		Tools:     anthTools,
		Stream:    req.Stream,
	}
}

func (c *Client) doRequest(ctx context.Context, body any) (*http.Response, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("anthropic: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/messages", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("anthropic: build request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic: http call failed: %w", err)
	}
	return resp, nil
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	anthReq := transformRequest(req)
	anthReq.Stream = false

	resp, err := c.doRequest(ctx, anthReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var anthResp anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&anthResp); err != nil {
		return nil, fmt.Errorf("anthropic: decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		msg := "upstream error"
		if anthResp.Error != nil {
			msg = anthResp.Error.Message
		}
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "upstream_error", msg, nil)
	}

	text := ""
	var toolCalls []provider.ToolCall

	for _, block := range anthResp.Content {
		if block.Type == "text" {
			text += block.Text
		} else if block.Type == "tool_use" {
			argsBytes, _ := json.Marshal(block.Input)
			toolCalls = append(toolCalls, provider.ToolCall{
				ID:   block.ID,
				Type: "function",
				Function: provider.FunctionCall{
					Name:      block.Name,
					Arguments: string(argsBytes),
				},
			})
		}
	}

	return &provider.ChatResponse{
		ID:    anthResp.ID,
		Model: anthResp.Model,
		Choices: []provider.Choice{
			{
				Index: 0,
				Message: provider.ChatMessage{
					Role:      "assistant",
					Content:   text,
					ToolCalls: toolCalls,
				},
				FinishReason: mapStopReason(anthResp.StopReason),
			},
		},
		Usage: provider.Usage{
			PromptTokens:     anthResp.Usage.InputTokens,
			CompletionTokens: anthResp.Usage.OutputTokens,
			TotalTokens:      anthResp.Usage.InputTokens + anthResp.Usage.OutputTokens,
		},
	}, nil
}

// mapStopReason translates Anthropic stop reasons into OpenAI-compatible
// finish_reason values so downstream clients behave consistently.
func mapStopReason(reason string) string {
	switch reason {
	case "tool_use":
		return "tool_calls"
	case "max_tokens":
		return "length"
	case "stop_sequence", "end_turn", "":
		return "stop"
	default:
		return reason
	}
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	anthReq := transformRequest(req)
	anthReq.Stream = true

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/messages", marshalJSON(anthReq))
	if err != nil {
		return nil, fmt.Errorf("anthropic: build stream request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic: stream request failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "upstream_error",
			fmt.Sprintf("anthropic stream returned status %d", resp.StatusCode), nil)
	}

	ch := make(chan provider.StreamEvent, 64)

	go func() {
		defer close(ch)
		defer resp.Body.Close()

		type contentBlockStart struct {
			Type         string `json:"type"`
			ContentBlock struct {
				Type  string `json:"type"`
				ID    string `json:"id,omitempty"`
				Name  string `json:"name,omitempty"`
				Input any    `json:"input,omitempty"`
			} `json:"content_block"`
		}
		type contentBlockDelta struct {
			Type  string `json:"type"`
			Delta struct {
				Type        string `json:"type"`
				Text        string `json:"text,omitempty"`
				PartialJSON string `json:"partial_json,omitempty"`
			} `json:"delta"`
		}
		type messageDelta struct {
			Type  string `json:"type"`
			Delta struct {
				StopReason string `json:"stop_reason,omitempty"`
			} `json:"delta"`
			Usage *struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			} `json:"usage,omitempty"`
		}
		type streamError struct {
			Type  string `json:"type"`
			Error struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}

		scanner := bufio.NewScanner(resp.Body)
		var eventType string
		var toolID, toolName string
		var toolArgs strings.Builder

		emitToolCall := func() {
			if toolID == "" {
				return
			}
			tc := provider.ToolCall{
				ID:   toolID,
				Type: "function",
				Function: provider.FunctionCall{
					Name:      toolName,
					Arguments: toolArgs.String(),
				},
			}
			toolID = ""
			toolName = ""
			toolArgs.Reset()
			select {
			case ch <- provider.StreamEvent{ToolCalls: []provider.ToolCall{tc}}:
			case <-ctx.Done():
			}
		}

		for scanner.Scan() {
			line := scanner.Text()

			if strings.HasPrefix(line, "event:") {
				eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
				continue
			}

			if !strings.HasPrefix(line, "data:") {
				continue
			}

			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" {
				continue
			}

			switch eventType {
			case "content_block_start":
				var ev contentBlockStart
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				if ev.ContentBlock.Type == "tool_use" {
					toolID = ev.ContentBlock.ID
					toolName = ev.ContentBlock.Name
					toolArgs.Reset()
				}

			case "content_block_delta":
				var ev contentBlockDelta
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				if ev.Delta.Type == "input_json_delta" && ev.Delta.PartialJSON != "" {
					toolArgs.WriteString(ev.Delta.PartialJSON)
				}
				if ev.Delta.Type == "text_delta" && ev.Delta.Text != "" {
					select {
					case ch <- provider.StreamEvent{Content: ev.Delta.Text}:
					case <-ctx.Done():
						return
					}
				}

			case "content_block_stop":
				emitToolCall()

			case "message_delta":
				var ev messageDelta
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				if ev.Usage != nil {
					total := ev.Usage.InputTokens + ev.Usage.OutputTokens
					select {
					case ch <- provider.StreamEvent{
						Usage: &provider.Usage{
							PromptTokens:     ev.Usage.InputTokens,
							CompletionTokens: ev.Usage.OutputTokens,
							TotalTokens:      total,
						},
					}:
					case <-ctx.Done():
						return
					}
				}
				if ev.Delta.StopReason != "" {
					select {
					case ch <- provider.StreamEvent{FinishReason: mapStopReason(ev.Delta.StopReason)}:
					case <-ctx.Done():
						return
					}
				}

			case "error":
				var ev streamError
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				select {
				case ch <- provider.StreamEvent{Err: normalize.NewGatewayError(http.StatusBadGateway, "api_error", "upstream_stream_error", ev.Error.Message, nil)}:
				default:
				}

			case "message_stop":
				return
			}
		}

		if err := scanner.Err(); err != nil {
			gwErr := normalize.NewGatewayError(http.StatusBadGateway, "api_error", "stream_read_error",
				"error reading anthropic stream", err)
			select {
			case ch <- provider.StreamEvent{Err: gwErr}:
			default:
			}
		}
	}()

	return ch, nil
}

// ensure compile-time interface compliance
var _ provider.Provider = (*Client)(nil)

var _ = time.Second

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "unsupported_model", "embeddings not supported by anthropic provider", nil)
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("anthropic: rerank not supported")
}

// ListModels queries Anthropic's GET /v1/models endpoint for live models.
func (c *Client) ListModels(ctx context.Context) ([]provider.DiscoveredModel, error) {
	url := c.baseURL + "/v1/models?limit=100"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("anthropic: create list-models request failed: %w", err)
	}
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic: list-models failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("anthropic: read list-models response failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "anthropic_list_models_failed", string(body), nil)
	}

	var parsed struct {
		Data []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("anthropic: parse list-models response failed: %w", err)
	}
	out := make([]provider.DiscoveredModel, 0, len(parsed.Data))
	for _, m := range parsed.Data {
		if m.ID == "" {
			continue
		}
		out = append(out, provider.DiscoveredModel{
			ID:          m.ID,
			DisplayName: m.DisplayName,
			OwnedBy:     "anthropic",
		})
	}
	return out, nil
}

func marshalJSON(v any) io.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}
