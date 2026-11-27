package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
)

func TestParseOpenAIResponsesRequest(t *testing.T) {
	payload := `{
		"model": "deepseek-reasoner",
		"instructions": "Be concise.",
		"max_output_tokens": 1024,
		"tools": [{"type":"function","name":"shell","description":"Run cmd","parameters":{"type":"object"}}],
		"tool_choice": {"type":"function","name":"shell"},
		"input": [
			{"type":"message","role":"developer","content":"System policy."},
			{"type":"message","role":"user","content":[{"type":"input_text","text":"Check status"},{"type":"input_image","image_url":"https://example.com/img.png"}]},
			{"type":"function_call","call_id":"call_1","name":"shell","arguments":"{\"cmd\":\"ls\"}"},
			{"type":"function_call_output","call_id":"call_1","output":"README.md"}
		]
	}`

	req, _, err := parseOpenAIResponsesRequest([]byte(payload))
	if err != nil {
		t.Fatalf("parseOpenAIResponsesRequest failed: %v", err)
	}
	if req.Model != "deepseek-reasoner" || req.MaxTokens == nil || *req.MaxTokens != 1024 {
		t.Fatalf("unexpected model/maxTokens: %+v", req)
	}
	// instructions + developer + user + assistant(function_call) + tool(function_call_output)
	if len(req.Messages) != 5 {
		t.Fatalf("expected 5 converted messages, got %d: %+v", len(req.Messages), req.Messages)
	}
	if req.Messages[0].Role != "system" || req.Messages[1].Role != "system" {
		t.Errorf("expected instructions/developer mapped to system: %+v", req.Messages[:2])
	}
	if req.Messages[2].Parts[1].ImageURL == nil {
		t.Errorf("expected input_image converted to ImageURL part: %+v", req.Messages[2])
	}
	if len(req.Messages[3].ToolCalls) != 1 || req.Messages[3].ToolCalls[0].ID != "call_1" {
		t.Errorf("expected function_call converted to assistant ToolCall: %+v", req.Messages[3])
	}
	if req.Messages[4].Role != "tool" || req.Messages[4].ToolCallID != "call_1" || req.Messages[4].Content != "README.md" {
		t.Errorf("expected function_call_output converted to tool message: %+v", req.Messages[4])
	}
	if len(req.Tools) != 1 || req.Tools[0].Function.Name != "shell" {
		t.Errorf("expected tools preserved: %+v", req.Tools)
	}
}

func TestRawHandler_ResponsesCrossDialectTranslation(t *testing.T) {
	h := newTestRawHandler()
	ctx := context.WithValue(context.Background(), gwMiddleware.ContextKeyOrgID, "org-a")

	// 1. Non-streaming translation
	reqBody := `{"model":"deepseek-reasoner","input":"Check Beijing weather"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(reqBody))
	rec := httptest.NewRecorder()
	h.Responses(rec, req.WithContext(ctx))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from translated /v1/responses, got %d (%s)", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if out["object"] != "response" || out["status"] != "completed" {
		t.Errorf("unexpected Responses envelope: %+v", out)
	}
	outputItems, ok := out["output"].([]any)
	if !ok || len(outputItems) != 3 {
		t.Fatalf("expected 3 output items (reasoning, message, function_call), got %+v", out["output"])
	}

	// 2. Streaming translation (zero buffering OpenAI Responses SSE)
	streamBody := `{"model":"deepseek-reasoner","stream":true,"input":"Stream Beijing weather"}`
	sReq := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(streamBody))
	sRec := httptest.NewRecorder()
	h.Responses(sRec, sReq.WithContext(ctx))

	if sRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for streamed /v1/responses, got %d (%s)", sRec.Code, sRec.Body.String())
	}
	sseText := sRec.Body.String()
	for _, expected := range []string{
		"event: response.created",
		"event: response.in_progress",
		`"type":"response.reasoning_summary_text.delta"`,
		`"type":"response.output_text.delta"`,
		`"type":"function_call"`,
		`"type":"response.function_call_arguments.delta"`,
		"event: response.completed",
	} {
		if !strings.Contains(sseText, expected) {
			t.Errorf("streamed Responses SSE missing %q\nfull output:\n%s", expected, sseText)
		}
	}
}
