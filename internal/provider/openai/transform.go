package openai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

type Transformer struct{}

func NewTransformer() *Transformer {
	return &Transformer{}
}

func (t *Transformer) SetupHeaders(req *http.Request, apiKey string) {
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		if !strings.HasPrefix(apiKey, "Bearer ") {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		} else {
			req.Header.Set("Authorization", apiKey)
		}
	}
}

func (t *Transformer) TransformRequest(req *provider.ChatRequest) ([]byte, error) {
	if req == nil {
		return nil, fmt.Errorf("openai: request cannot be nil")
	}

	modelToUse := req.Model
	if req.UpstreamModel != "" {
		modelToUse = req.UpstreamModel
	}

	var payload map[string]interface{}
	if len(req.RawPayload) > 0 {
		if err := json.Unmarshal(req.RawPayload, &payload); err != nil {
			return nil, fmt.Errorf("openai: failed to unmarshal raw payload: %w", err)
		}
	} else {
		payload = make(map[string]interface{})
		payload["messages"] = t.buildMessages(req.Messages)
		if req.Temperature != nil {
			payload["temperature"] = *req.Temperature
		}
		if req.TopP != nil {
			payload["top_p"] = *req.TopP
		}
		if req.MaxTokens != nil {
			payload["max_tokens"] = *req.MaxTokens
		}
		if len(req.Tools) > 0 {
			payload["tools"] = req.Tools
		}
		if req.ToolChoice != nil {
			payload["tool_choice"] = req.ToolChoice
		}
		if req.ResponseFormat != nil {
			payload["response_format"] = req.ResponseFormat
		}
	}

	payload["model"] = modelToUse
	payload["stream"] = req.Stream

	// Inject stream_options: {include_usage: true} for streaming requests to receive token usage in SSE chunks
	if req.Stream {
		var streamOpts map[string]interface{}
		if existing, ok := payload["stream_options"].(map[string]interface{}); ok {
			streamOpts = existing
		} else {
			streamOpts = make(map[string]interface{})
		}
		streamOpts["include_usage"] = true
		payload["stream_options"] = streamOpts
	}

	return json.Marshal(payload)
}

// buildMessages serializes normalized messages into OpenAI wire format,
// preserving multimodal content parts, tool calls, tool_call_id and name.
// The normalized model keeps Content as a plain string for providers that only
// accept text; when Parts are present they are emitted as the content array so
// vision payloads survive the gateway intact.
func (t *Transformer) buildMessages(msgs []provider.ChatMessage) []map[string]any {
	out := make([]map[string]any, 0, len(msgs))
	for _, m := range msgs {
		msg := map[string]any{"role": m.Role}

		if len(m.Parts) > 0 {
			parts := make([]map[string]any, 0, len(m.Parts))
			for _, p := range m.Parts {
				switch {
				case p.Type == "image_url" && p.ImageURL != nil:
					img := map[string]any{"url": p.ImageURL.URL}
					if p.ImageURL.Detail != "" {
						img["detail"] = p.ImageURL.Detail
					}
					parts = append(parts, map[string]any{"type": "image_url", "image_url": img})
				default:
					parts = append(parts, map[string]any{"type": "text", "text": p.Text})
				}
			}
			msg["content"] = parts
		} else {
			msg["content"] = m.Content
		}

		if len(m.ToolCalls) > 0 {
			msg["tool_calls"] = m.ToolCalls
		}
		if m.ToolCallID != "" {
			msg["tool_call_id"] = m.ToolCallID
		}
		if m.Name != "" {
			msg["name"] = m.Name
		}
		out = append(out, msg)
	}
	return out
}

func (t *Transformer) TransformResponse(respBody []byte, statusCode int) (*provider.ChatResponse, error) {
	if statusCode >= 400 {
		return nil, t.NormalizeError(statusCode, respBody)
	}

	var chatResp provider.ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("openai: failed to parse response JSON: %w", err)
	}
	return &chatResp, nil
}

type openAISSEChunk struct {
	ID      string `json:"id"`
	Choices []struct {
		Delta struct {
			Role             string              `json:"role"`
			Content          string              `json:"content"`
			ReasoningContent string              `json:"reasoning_content"`
			ToolCalls        []provider.ToolCall `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *provider.Usage `json:"usage,omitempty"`
}

func (t *Transformer) TransformStreamChunk(chunk []byte) (*provider.StreamEvent, error) {
	line := strings.TrimSpace(string(chunk))
	if line == "" {
		return nil, nil
	}

	// Remove SSE "data: " prefix if present
	if strings.HasPrefix(line, "data:") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
	}

	if line == "[DONE]" {
		return &provider.StreamEvent{RawChunk: chunk}, nil
	}

	var sse openAISSEChunk
	if err := json.Unmarshal([]byte(line), &sse); err != nil {
		// Non-JSON chunk or partial line
		return &provider.StreamEvent{RawChunk: chunk}, nil
	}

	event := &provider.StreamEvent{
		ID:       sse.ID,
		Usage:    sse.Usage,
		RawChunk: chunk,
	}

	if len(sse.Choices) > 0 {
		event.Content = sse.Choices[0].Delta.Content
		event.ReasoningContent = sse.Choices[0].Delta.ReasoningContent
		event.Role = sse.Choices[0].Delta.Role
		event.ToolCalls = sse.Choices[0].Delta.ToolCalls
	}

	return event, nil
}

func (t *Transformer) NormalizeError(statusCode int, respBody []byte) *normalize.GatewayError {
	var openAIError struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Param   string `json:"param"`
			Code    string `json:"code"`
		} `json:"error"`
	}

	msg := string(respBody)
	code := "upstream_error"
	errType := "api_error"

	if err := json.Unmarshal(respBody, &openAIError); err == nil && openAIError.Error.Message != "" {
		msg = openAIError.Error.Message
		if openAIError.Error.Code != "" {
			code = openAIError.Error.Code
		}
		if openAIError.Error.Type != "" {
			errType = openAIError.Error.Type
		}
	}

	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return normalize.NewGatewayError(statusCode, errType, "invalid_api_key", msg, nil)
	case http.StatusTooManyRequests:
		return normalize.NewGatewayError(statusCode, errType, "rate_limit_exceeded", msg, nil)
	case http.StatusBadGateway, http.StatusServiceUnavailable:
		return normalize.NewGatewayError(statusCode, errType, "no_healthy_upstream", msg, nil)
	case http.StatusGatewayTimeout:
		return normalize.NewGatewayError(statusCode, errType, "upstream_timeout", msg, nil)
	default:
		return normalize.NewGatewayError(statusCode, errType, code, msg, nil)
	}
}
