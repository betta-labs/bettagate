package openai

import (
	"encoding/json"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestTransformRequest_PreservesVisionPartsAndToolCalls(t *testing.T) {
	tr := NewTransformer()

	req := &provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{
				Role: "assistant",
				ToolCalls: []provider.ToolCall{
					{
						ID:   "call_1",
						Type: "function",
						Function: provider.FunctionCall{
							Name:      "get_weather",
							Arguments: `{"city":"Shanghai"}`,
						},
					},
				},
			},
			{Role: "tool", Content: `{"temp":25}`, ToolCallID: "call_1", Name: "get_weather"},
			{
				Role: "user",
				Parts: []provider.ContentPart{
					{Type: "text", Text: "What is this?"},
					{Type: "image_url", ImageURL: &provider.ImageURL{URL: "data:image/png;base64,AAAA", Detail: "high"}},
				},
			},
		},
	}

	raw, err := tr.TransformRequest(req)
	if err != nil {
		t.Fatalf("TransformRequest failed: %v", err)
	}

	var payload struct {
		Messages []json.RawMessage `json:"messages"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("failed to decode payload: %v", err)
	}
	if len(payload.Messages) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(payload.Messages))
	}

	// Assistant tool_calls must be in the wire payload.
	var assistant struct {
		Role      string              `json:"role"`
		ToolCalls []provider.ToolCall `json:"tool_calls"`
	}
	if err := json.Unmarshal(payload.Messages[0], &assistant); err != nil {
		t.Fatalf("decode assistant message: %v", err)
	}
	if len(assistant.ToolCalls) != 1 || assistant.ToolCalls[0].ID != "call_1" {
		t.Errorf("assistant tool_calls lost: %+v", assistant)
	}

	// Tool result must keep tool_call_id.
	var toolMsg struct {
		Role       string `json:"role"`
		Content    string `json:"content"`
		ToolCallID string `json:"tool_call_id"`
	}
	if err := json.Unmarshal(payload.Messages[1], &toolMsg); err != nil {
		t.Fatalf("decode tool message: %v", err)
	}
	if toolMsg.ToolCallID != "call_1" || toolMsg.Role != "tool" {
		t.Errorf("tool_call_id lost: %+v", toolMsg)
	}

	// Vision parts must be emitted as a content array, not a plain string.
	var userMsg struct {
		Role    string            `json:"role"`
		Content []json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(payload.Messages[2], &userMsg); err != nil {
		t.Fatalf("decode user message: %v", err)
	}
	if len(userMsg.Content) != 2 {
		t.Fatalf("expected 2 content parts in wire payload, got %d", len(userMsg.Content))
	}
	var first struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(userMsg.Content[0], &first); err != nil {
		t.Fatalf("decode first part: %v", err)
	}
	if first.Type != "text" || first.Text != "What is this?" {
		t.Errorf("unexpected first part: %+v", first)
	}
	var second struct {
		Type     string `json:"type"`
		ImageURL struct {
			URL    string `json:"url"`
			Detail string `json:"detail"`
		} `json:"image_url"`
	}
	if err := json.Unmarshal(userMsg.Content[1], &second); err != nil {
		t.Fatalf("decode second part: %v", err)
	}
	if second.Type != "image_url" || second.ImageURL.URL != "data:image/png;base64,AAAA" || second.ImageURL.Detail != "high" {
		t.Errorf("image part lost: %+v", second)
	}
}

func TestTransformRequest_PlainTextMessages(t *testing.T) {
	tr := NewTransformer()
	raw, err := tr.TransformRequest(&provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "hello"},
		},
	})
	if err != nil {
		t.Fatalf("TransformRequest failed: %v", err)
	}

	var payload struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("failed to decode payload: %v", err)
	}
	if len(payload.Messages) != 1 || payload.Messages[0].Content != "hello" {
		t.Errorf("plain text message mangled: %+v", payload.Messages)
	}
}
