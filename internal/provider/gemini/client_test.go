package gemini

import (
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestTransformRequest_MultiTurnToolUse(t *testing.T) {
	req := &provider.ChatRequest{
		Model: "gemini-1.5-pro",
		Messages: []provider.ChatMessage{
			{Role: "system", Content: "You are helpful."},
			{
				Role:    "assistant",
				Content: "",
				ToolCalls: []provider.ToolCall{
					{
						ID:   "fc_1",
						Type: "function",
						Function: provider.FunctionCall{
							Name:      "get_weather",
							Arguments: `{"city":"Shanghai"}`,
						},
					},
				},
			},
			{Role: "tool", Content: "25C", ToolCallID: "fc_1", Name: "get_weather"},
		},
		Tools: []provider.Tool{
			{
				Type: "function",
				Function: provider.FunctionDefinition{
					Name:       "get_weather",
					Parameters: map[string]any{"type": "object"},
				},
			},
		},
	}

	gemReq := transformRequest(req)
	if gemReq.SystemInstruction == nil {
		t.Fatal("expected systemInstruction to be set")
	}
	if len(gemReq.Contents) != 2 {
		t.Fatalf("expected 2 contents (model + user), got %d", len(gemReq.Contents))
	}

	model := gemReq.Contents[0]
	if model.Role != "model" {
		t.Errorf("expected model role, got %q", model.Role)
	}
	foundCall := false
	for _, p := range model.Parts {
		if p.FunctionCall != nil && p.FunctionCall.Name == "get_weather" {
			foundCall = true
			if p.FunctionCall.Args == nil || p.FunctionCall.Args["city"] != "Shanghai" {
				t.Errorf("function call args not converted: %+v", p.FunctionCall.Args)
			}
		}
	}
	if !foundCall {
		t.Errorf("expected functionCall part, got: %+v", model.Parts)
	}

	user := gemReq.Contents[1]
	if user.Role != "user" {
		t.Errorf("tool result should be a user turn, got %q", user.Role)
	}
	if len(user.Parts) != 1 || user.Parts[0].FunctionResponse == nil || user.Parts[0].FunctionResponse.Name != "get_weather" {
		t.Errorf("expected functionResponse part, got: %+v", user.Parts)
	}
	if len(gemReq.Tools) != 1 || len(gemReq.Tools[0].FunctionDeclarations) != 1 {
		t.Errorf("tools not converted: %+v", gemReq.Tools)
	}
}
