package anthropic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

func (c *Client) ID() string               { return c.id }
func (c *Client) Name() string             { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeAnthropic }

// --- Anthropic request/response types ---

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	Messages  []anthropicMessage `json:"messages"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Stream    bool               `json:"stream,omitempty"`
}

type anthropicContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type anthropicResponse struct {
	ID      string             `json:"id"`
	Model   string             `json:"model"`
	Content []anthropicContent `json:"content"`
	Usage   anthropicUsage     `json:"usage"`
	Error   *anthropicError    `json:"error,omitempty"`
}

type anthropicError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// transformRequest converts a provider.ChatRequest to the Anthropic Messages API format.
// Extracts system messages into the top-level "system" field.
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
	for _, m := range req.Messages {
		if m.Role == "system" {
			system = m.Content
		} else {
			msgs = append(msgs, anthropicMessage{Role: m.Role, Content: m.Content})
		}
	}

	return anthropicRequest{
		Model:     model,
		Messages:  msgs,
		MaxTokens: maxTokens,
		System:    system,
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
	if len(anthResp.Content) > 0 {
		text = anthResp.Content[0].Text
	}

	return &provider.ChatResponse{
		ID:    anthResp.ID,
		Model: anthResp.Model,
		Choices: []provider.Choice{
			{
				Index:        0,
				Message:      provider.ChatMessage{Role: "assistant", Content: text},
				FinishReason: "stop",
			},
		},
		Usage: provider.Usage{
			PromptTokens:     anthResp.Usage.InputTokens,
			CompletionTokens: anthResp.Usage.OutputTokens,
			TotalTokens:      anthResp.Usage.InputTokens + anthResp.Usage.OutputTokens,
		},
	}, nil
}

// ChatStream implements streaming via Anthropic's SSE stream.
// Events are converted to provider.StreamEvent and sent on the returned channel.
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

		type deltaEvent struct {
			Type  string `json:"type"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
			Usage *struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			} `json:"usage,omitempty"`
		}

		scanner := bufio.NewScanner(resp.Body)
		var eventType string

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
			case "content_block_delta":
				var ev deltaEvent
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				if ev.Delta.Text != "" {
					select {
					case ch <- provider.StreamEvent{Content: ev.Delta.Text}:
					case <-ctx.Done():
						return
					}
				}

			case "message_delta":
				// Contains final usage
				var ev deltaEvent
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

			case "message_stop", "error":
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

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "unsupported_model", "embeddings not supported by anthropic provider", nil)
}

func marshalJSON(v any) *bytes.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

// ensure compile-time interface compliance
var _ provider.Provider = (*Client)(nil)

// Keep for testing purposes — zero sleep passthrough
var _ = time.Second
