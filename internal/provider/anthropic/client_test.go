package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestTransformRequest_MultiTurnToolUse(t *testing.T) {
	req := &provider.ChatRequest{
		Model:         "claude-3-5-sonnet",
		UpstreamModel: "claude-3-5-sonnet-20241022",
		MaxTokens:     intPtr(1024),
		Messages: []provider.ChatMessage{
			{Role: "system", Content: "You are a helpful assistant."},
			{
				Role:    "assistant",
				Content: "Let me check the weather.",
				ToolCalls: []provider.ToolCall{
					{
						ID:   "toolu_123",
						Type: "function",
						Function: provider.FunctionCall{
							Name:      "get_weather",
							Arguments: `{"city":"Shanghai"}`,
						},
					},
				},
			},
			{Role: "tool", Content: "25C", ToolCallID: "toolu_123", Name: "get_weather"},
		},
		Tools: []provider.Tool{
			{
				Type: "function",
				Function: provider.FunctionDefinition{
					Name:        "get_weather",
					Description: "Get weather",
					Parameters:  map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}},
				},
			},
		},
	}

	anthReq := transformRequest(req)
	if anthReq.System != "You are a helpful assistant." {
		t.Errorf("system message lost: %q", anthReq.System)
	}
	if len(anthReq.Messages) != 2 {
		t.Fatalf("expected 2 messages (assistant + tool-result user), got %d", len(anthReq.Messages))
	}

	assistant := anthReq.Messages[0]
	if assistant.Role != "assistant" {
		t.Errorf("expected assistant role, got %q", assistant.Role)
	}
	foundToolUse := false
	for _, p := range assistant.Content {
		if p.Type == "tool_use" && p.ID == "toolu_123" && p.Name == "get_weather" {
			foundToolUse = true
			if p.Input == nil {
				t.Error("tool_use input missing")
			}
		}
	}
	if !foundToolUse {
		t.Errorf("expected tool_use content block, got: %+v", assistant.Content)
	}

	toolResult := anthReq.Messages[1]
	if toolResult.Role != "user" {
		t.Errorf("tool results must be wrapped in a user turn, got %q", toolResult.Role)
	}
	if len(toolResult.Content) != 1 || toolResult.Content[0].Type != "tool_result" || toolResult.Content[0].ToolUseID != "toolu_123" {
		t.Errorf("expected tool_result block with tool_use_id, got: %+v", toolResult.Content)
	}
	if anthReq.MaxTokens != 1024 {
		t.Errorf("max_tokens not honored: %d", anthReq.MaxTokens)
	}
	if len(anthReq.Tools) != 1 || anthReq.Tools[0].Name != "get_weather" {
		t.Errorf("tools not converted: %+v", anthReq.Tools)
	}
}

func TestChatStream_EmitsToolUseAndFinishReason(t *testing.T) {
	events := []string{
		`{"type":"message_start","message":{"id":"msg_1","model":"claude-3-5-sonnet"}}`,
		`{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{}}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"city\":\"Shang"}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"hai\"}"}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"input_tokens":10,"output_tokens":5}}`,
		`{"type":"message_stop"}`,
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		for _, ev := range events {
			_, _ = fmt.Fprintf(w, "event: %s\n", evType(ev))
			_, _ = fmt.Fprintf(w, "data: %s\n\n", ev)
		}
	}))
	defer srv.Close()

	client := NewClient("prov-a", "Anthropic", srv.URL, "sk-ant-test", nil)
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model: "claude-3-5-sonnet",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "weather in Shanghai?"},
		},
	})
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}

	var gotToolCall *provider.ToolCall
	var gotFinish string
	var gotUsage *provider.Usage

	for ev := range ch {
		if len(ev.ToolCalls) > 0 {
			tc := ev.ToolCalls[0]
			gotToolCall = &tc
		}
		if ev.FinishReason != "" {
			gotFinish = ev.FinishReason
		}
		if ev.Usage != nil {
			gotUsage = ev.Usage
		}
		if ev.Err != nil {
			t.Fatalf("unexpected stream error: %v", ev.Err)
		}
	}

	if gotToolCall == nil {
		t.Fatal("expected tool_use event in stream")
	}
	if gotToolCall.ID != "toolu_1" || gotToolCall.Function.Name != "get_weather" {
		t.Errorf("unexpected tool call: %+v", gotToolCall)
	}
	if !strings.Contains(gotToolCall.Function.Arguments, "Shanghai") {
		t.Errorf("tool arguments not accumulated: %q", gotToolCall.Function.Arguments)
	}
	if gotFinish != "tool_calls" {
		t.Errorf("expected finish_reason tool_calls, got %q", gotFinish)
	}
	if gotUsage == nil || gotUsage.TotalTokens != 15 {
		t.Errorf("expected usage from message_delta, got %+v", gotUsage)
	}
}

func TestMapStopReason(t *testing.T) {
	cases := map[string]string{
		"tool_use":      "tool_calls",
		"max_tokens":    "length",
		"end_turn":      "stop",
		"stop_sequence": "stop",
		"":              "stop",
	}
	for in, want := range cases {
		if got := mapStopReason(in); got != want {
			t.Errorf("mapStopReason(%q) = %q, want %q", in, got, want)
		}
	}
}

func evType(s string) string {
	var v struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal([]byte(s), &v)
	return v.Type
}

func intPtr(i int) *int {
	return &i
}
