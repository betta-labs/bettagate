package handler

import (
	"encoding/json"
	"net/http"

	"github.com/betta-labs/bettagate/internal/provider"
)

// openAIChatRequest mirrors the OpenAI Chat Completions request body. It is the
// single parsing surface for /v1/chat/completions: every field the client may
// send is decoded here and forwarded into provider.ChatRequest so adapters can
// translate tool calling, structured output, reasoning params, and vision parts.
type openAIChatRequest struct {
	Model            string                   `json:"model"`
	Messages         []openAIChatMessage      `json:"messages"`
	Temperature      *float64                 `json:"temperature,omitempty"`
	TopP             *float64                 `json:"top_p,omitempty"`
	TopK             *int                     `json:"top_k,omitempty"`
	MaxTokens        *int                     `json:"max_tokens,omitempty"`
	Stop             []string                 `json:"stop,omitempty"`
	Seed             *int                     `json:"seed,omitempty"`
	N                *int                     `json:"n,omitempty"`
	PresencePenalty  *float64                 `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64                 `json:"frequency_penalty,omitempty"`
	Stream           bool                     `json:"stream,omitempty"`
	User             string                   `json:"user,omitempty"`
	Tools            []provider.Tool          `json:"tools,omitempty"`
	ToolChoice       any                      `json:"tool_choice,omitempty"` // "auto"|"none"|"required"|{type:function,...}
	ResponseFormat   *provider.ResponseFormat `json:"response_format,omitempty"`
}

// openAIChatMessage mirrors a single OpenAI message. Content is kept as raw JSON
// because OpenAI allows either a plain string (text) or an array of content
// parts (vision / multimodal). parseMessageContent normalizes both into the
// provider.ChatMessage model.
type openAIChatMessage struct {
	Role       string              `json:"role"`
	Content    json.RawMessage     `json:"content,omitempty"`
	ToolCalls  []provider.ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string              `json:"tool_call_id,omitempty"`
	Name       string              `json:"name,omitempty"`
}

// toProviderMessage converts a parsed OpenAI message into the provider model,
// handling both string and array (multimodal) content shapes.
func (m openAIChatMessage) toProviderMessage() provider.ChatMessage {
	pm := provider.ChatMessage{
		Role:       m.Role,
		ToolCalls:  m.ToolCalls,
		ToolCallID: m.ToolCallID,
		Name:       m.Name,
	}
	pm.Content, pm.Parts = parseMessageContent(m.Content)
	return pm
}

// parseMessageContent decodes an OpenAI content field which may be a JSON string
// or a JSON array of content parts (e.g. [{"type":"text","text":"..."},
// {"type":"image_url","image_url":{"url":"..."}}]).
func parseMessageContent(raw json.RawMessage) (string, []provider.ContentPart) {
	if len(raw) == 0 {
		return "", nil
	}
	switch raw[0] {
	case '"':
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s, nil
		}
	case '[':
		var parts []provider.ContentPart
		if err := json.Unmarshal(raw, &parts); err == nil {
			// Also extract a concatenated plain-text view for providers that
			// only accept string content (e.g. older adapters / logging).
			text := ""
			for _, p := range parts {
				if p.Type == "text" && p.Text != "" {
					if text != "" {
						text += "\n"
					}
					text += p.Text
				}
			}
			return text, parts
		}
	}
	return "", nil
}

// toProviderRequest builds a provider.ChatRequest from the parsed OpenAI body.
func (body *openAIChatRequest) toProviderRequest() *provider.ChatRequest {
	msgs := make([]provider.ChatMessage, 0, len(body.Messages))
	for _, m := range body.Messages {
		msgs = append(msgs, m.toProviderMessage())
	}
	return &provider.ChatRequest{
		Model:            body.Model,
		Messages:         msgs,
		Stream:           body.Stream,
		Temperature:      body.Temperature,
		TopP:             body.TopP,
		TopK:             body.TopK,
		MaxTokens:        body.MaxTokens,
		Stop:             body.Stop,
		Seed:             body.Seed,
		N:                body.N,
		PresencePenalty:  body.PresencePenalty,
		FrequencyPenalty: body.FrequencyPenalty,
		User:             body.User,
		Tools:            body.Tools,
		ToolChoice:       body.ToolChoice,
		ResponseFormat:   body.ResponseFormat,
	}
}

// bytesHasNewline reports whether a raw SSE chunk already ends with a blank line
// (the SSE frame terminator). Used to avoid double-terminating passthrough chunks.
func bytesHasNewline(b []byte) bool {
	return len(b) >= 2 && b[len(b)-1] == '\n' && b[len(b)-2] == '\n'
}

// writeJSONSSE is a shared helper that writes one OpenAI-format SSE data frame.
func writeJSONSSE(w http.ResponseWriter, flusher http.Flusher, v any) {
	b, _ := json.Marshal(v)
	_, _ = w.Write([]byte("data: "))
	_, _ = w.Write(b)
	_, _ = w.Write([]byte("\n\n"))
	flusher.Flush()
}
