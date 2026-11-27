package plugin

import (
	"context"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/pkg/pii"
)

func TestPluginLifecycle(t *testing.T) {
	piiEngine := pii.NewNativeEngine()
	piiPlugin := NewPIIPlugin(piiEngine)
	runner := NewRunner(piiPlugin)

	pCtx := NewPluginContext("req-123", "org-1", "app-1", "proj-1", "key-1", "gpt-4o")
	req := &provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Hello, my email is alice@example.com and phone is 13812345678."},
		},
	}

	// 1. OnRequest
	err := runner.ExecuteOnRequest(context.Background(), pCtx, req)
	if err != nil {
		t.Fatalf("ExecuteOnRequest failed: %v", err)
	}

	if strings.Contains(req.Messages[0].Content, "alice@example.com") {
		t.Fatalf("PII leaked in request message: %s", req.Messages[0].Content)
	}
	if !strings.Contains(req.Messages[0].Content, "[EMAIL_1]") {
		t.Fatalf("expected [EMAIL_1] placeholder, got: %s", req.Messages[0].Content)
	}
	if len(pCtx.Detections) < 2 {
		t.Fatalf("expected at least 2 detections in pCtx, got: %d", len(pCtx.Detections))
	}

	// 2. OnResponse (Non-streaming)
	resp := &provider.ChatResponse{
		Choices: []provider.Choice{
			{
				Message: provider.ChatMessage{
					Role:    "assistant",
					Content: "I have registered [EMAIL_1] with phone [PHONE_1].",
				},
			},
		},
	}

	err = runner.ExecuteOnResponse(context.Background(), pCtx, resp)
	if err != nil {
		t.Fatalf("ExecuteOnResponse failed: %v", err)
	}

	expectedContent := "I have registered alice@example.com with phone 13812345678."
	if resp.Choices[0].Message.Content != expectedContent {
		t.Errorf("expected restored content %q, got %q", expectedContent, resp.Choices[0].Message.Content)
	}

	// 3. OnStreamEvent
	event := &provider.StreamEvent{
		Content: "Contact: [EMAIL_1]",
	}

	err = runner.ExecuteOnStreamEvent(context.Background(), pCtx, event)
	if err != nil {
		t.Fatalf("ExecuteOnStreamEvent failed: %v", err)
	}

	if event.Content != "Contact: alice@example.com" {
		t.Errorf("stream event restore mismatch: got %q", event.Content)
	}
}

func TestPIIPluginBlockAction(t *testing.T) {
	piiEngine := pii.NewNativeEngine()
	piiPlugin := NewPIIPlugin(piiEngine)
	runner := NewRunner(piiPlugin)

	pCtx := NewPluginContext("req-456", "org-1", "app-1", "proj-1", "key-1", "gpt-4o")
	pCtx.PIIAction = pii.ActionBlock

	req := &provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Sensitive key: sk-12345678901234567890abcdef"},
		},
	}

	err := runner.ExecuteOnRequest(context.Background(), pCtx, req)
	if err == nil {
		t.Fatalf("expected error for ActionBlock when PII is present, got nil")
	}
}

func TestPIIPluginToolCallsAndSplitStream(t *testing.T) {
	piiPlugin := NewPIIPlugin(pii.NewNativeEngine())
	runner := NewRunner(piiPlugin)

	pCtx := NewPluginContext("req-tool", "org-1", "app-1", "proj-1", "key-1", "gpt-5.2")
	req := &provider.ChatRequest{
		Model: "gpt-5.2",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Send summary to bob@corp.com"},
			{
				Role: "assistant",
				ToolCalls: []provider.ToolCall{
					{
						Index:    0,
						ID:       "call_prev",
						Type:     "function",
						Function: provider.FunctionCall{Name: "lookup", Arguments: `{"email":"alice@corp.com"}`},
					},
				},
			},
		},
	}

	if err := runner.ExecuteOnRequest(context.Background(), pCtx, req); err != nil {
		t.Fatalf("ExecuteOnRequest: %v", err)
	}
	if strings.Contains(req.Messages[1].ToolCalls[0].Function.Arguments, "alice@corp.com") {
		t.Fatalf("expected assistant historical tool_call arguments to be anonymized, got %s", req.Messages[1].ToolCalls[0].Function.Arguments)
	}

	// Non-streaming tool call argument restoration
	resp := &provider.ChatResponse{
		Choices: []provider.Choice{
			{
				Message: provider.ChatMessage{
					Role: "assistant",
					ToolCalls: []provider.ToolCall{
						{
							Index:    0,
							ID:       "call_1",
							Type:     "function",
							Function: provider.FunctionCall{Name: "send_mail", Arguments: `{"to":"[EMAIL_1]"}`},
						},
					},
				},
			},
		},
	}
	if err := runner.ExecuteOnResponse(context.Background(), pCtx, resp); err != nil {
		t.Fatalf("ExecuteOnResponse: %v", err)
	}
	if got := resp.Choices[0].Message.ToolCalls[0].Function.Arguments; got != `{"to":"bob@corp.com"}` {
		t.Errorf("expected restored non-stream tool arguments, got %q", got)
	}

	// Streaming tool call argument split across chunks (`[EMA` + `IL_1]"}`)
	chunks := []string{`{"to":"[EMA`, `IL_1]"}`}
	var rebuilt strings.Builder
	for _, part := range chunks {
		ev := &provider.StreamEvent{
			ToolCalls: []provider.ToolCall{
				{
					Index:    0,
					ID:       "call_stream",
					Type:     "function",
					Function: provider.FunctionCall{Name: "send_mail", Arguments: part},
				},
			},
			RawChunk: []byte(`{"raw":"stale"}`),
		}
		if err := runner.ExecuteOnStreamEvent(context.Background(), pCtx, ev); err != nil {
			t.Fatalf("ExecuteOnStreamEvent: %v", err)
		}
		if ev.ToolCalls[0].Function.Arguments != "" {
			rebuilt.WriteString(ev.ToolCalls[0].Function.Arguments)
		}
	}
	if restorer := pCtx.ToolArgRestorers[0]; restorer != nil {
		rebuilt.WriteString(restorer.Flush())
	}
	if rebuilt.String() != `{"to":"bob@corp.com"}` {
		t.Errorf("expected restored streamed tool arguments, got %q", rebuilt.String())
	}
}
