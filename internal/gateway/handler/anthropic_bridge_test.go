package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/routing"
)

type bridgeMockChatProvider struct{}

func (m *bridgeMockChatProvider) ID() string                  { return "prov-deepseek" }
func (m *bridgeMockChatProvider) Name() string                { return "deepseek-mock" }
func (m *bridgeMockChatProvider) Type() provider.ProviderType { return provider.ProviderTypeDeepSeek }
func (m *bridgeMockChatProvider) Capabilities() provider.Capabilities {
	return provider.Capabilities{Chat: true, Stream: true, Tools: true, Vision: true}
}
func (m *bridgeMockChatProvider) Embeddings(context.Context, *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	return nil, nil
}
func (m *bridgeMockChatProvider) Rerank(context.Context, *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, nil
}
func (m *bridgeMockChatProvider) Chat(_ context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	return &provider.ChatResponse{
		ID:    "chatcmpl-ds-1",
		Model: req.UpstreamModel,
		Choices: []provider.Choice{
			{
				Index: 0,
				Message: provider.ChatMessage{
					Role:             "assistant",
					ReasoningContent: "Checking weather tool.",
					Content:          "Calling tool now.",
					ToolCalls: []provider.ToolCall{
						{
							Index:    0,
							ID:       "call_w_1",
							Type:     "function",
							Function: provider.FunctionCall{Name: "get_weather", Arguments: `{"city":"Beijing"}`},
						},
					},
				},
				FinishReason: "tool_calls",
			},
		},
		Usage: provider.Usage{PromptTokens: 12, CompletionTokens: 8, TotalTokens: 20},
	}, nil
}
func (m *bridgeMockChatProvider) ChatStream(_ context.Context, _ *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	ch := make(chan provider.StreamEvent, 5)
	ch <- provider.StreamEvent{Role: "assistant", ReasoningContent: "Think"}
	ch <- provider.StreamEvent{Content: "Ans"}
	ch <- provider.StreamEvent{
		ToolCalls: []provider.ToolCall{
			{Index: 0, ID: "call_w_stream", Type: "function", Function: provider.FunctionCall{Name: "get_weather", Arguments: `{"city":`}},
		},
	}
	ch <- provider.StreamEvent{
		ToolCalls: []provider.ToolCall{
			{Index: 0, Type: "function", Function: provider.FunctionCall{Arguments: `"Shanghai"}`}},
		},
		FinishReason: "tool_calls",
		Usage:        &provider.Usage{PromptTokens: 10, CompletionTokens: 6, TotalTokens: 16},
	}
	close(ch)
	return ch, nil
}

func newTestRawHandler() *RawHandler {
	resolver := routing.NewMemoryResolver()
	resolver.RegisterResolvedRoute(&routing.ResolvedRoute{
		MatchModel: "deepseek-reasoner",
		Strategy:   "explicit",
		Targets: []routing.RouteTarget{
			{ProviderID: "prov-deepseek", ModelID: "deepseek-reasoner", UpstreamModel: "deepseek-reasoner", Priority: 1, Weight: 100},
		},
	})
	lookup := func(providerID string) (provider.Provider, error) {
		return &bridgeMockChatProvider{}, nil
	}
	pl := pipeline.NewDataPipeline(nil, resolver, lookup, nil, nil, nil, nil)
	return &RawHandler{Pipeline: pl}
}

func TestParseAnthropicMessagesRequest(t *testing.T) {
	payload := `{
		"model": "deepseek-reasoner",
		"system": [{"type":"text","text":"You are a coding assistant."}],
		"max_tokens": 2048,
		"tools": [{"name":"read_file","description":"Read file","input_schema":{"type":"object"}}],
		"tool_choice": {"type":"tool","name":"read_file"},
		"messages": [
			{"role":"user","content":[{"type":"text","text":"Inspect"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AQID"}}]},
			{"role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"read_file","input":{"path":"go.mod"}}]},
			{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"module bettagate"}]}
		]
	}`

	req, _, err := parseAnthropicMessagesRequest([]byte(payload))
	if err != nil {
		t.Fatalf("parseAnthropicMessagesRequest failed: %v", err)
	}
	if req.Model != "deepseek-reasoner" || req.MaxTokens == nil || *req.MaxTokens != 2048 {
		t.Fatalf("unexpected model/maxTokens: %+v", req)
	}
	if len(req.Messages) != 4 { // system + user(multimodal) + assistant(tool_use) + tool(tool_result)
		t.Fatalf("expected 4 converted messages, got %d: %+v", len(req.Messages), req.Messages)
	}
	if req.Messages[0].Role != "system" || req.Messages[1].Parts[1].ImageURL == nil {
		t.Errorf("system or image part conversion mismatch: %+v", req.Messages[:2])
	}
	if len(req.Messages[2].ToolCalls) != 1 || req.Messages[2].ToolCalls[0].ID != "toolu_1" {
		t.Errorf("tool_use conversion mismatch: %+v", req.Messages[2])
	}
	if req.Messages[3].Role != "tool" || req.Messages[3].ToolCallID != "toolu_1" || req.Messages[3].Content != "module bettagate" {
		t.Errorf("tool_result conversion mismatch: %+v", req.Messages[3])
	}
	if len(req.Tools) != 1 || req.Tools[0].Function.Name != "read_file" {
		t.Errorf("tools conversion mismatch: %+v", req.Tools)
	}
}

func TestRawHandler_AnthropicCrossDialectTranslation(t *testing.T) {
	h := newTestRawHandler()
	ctx := context.WithValue(context.Background(), gwMiddleware.ContextKeyOrgID, "org-a")

	// 1. Non-streaming translation
	reqBody := `{"model":"deepseek-reasoner","max_tokens":512,"messages":[{"role":"user","content":"What is the weather?"}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(reqBody))
	rec := httptest.NewRecorder()
	h.Messages(rec, req.WithContext(ctx))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from translated /v1/messages, got %d (%s)", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if out["type"] != "message" || out["stop_reason"] != "tool_use" {
		t.Errorf("unexpected Anthropic envelope: %+v", out)
	}
	blocks, ok := out["content"].([]any)
	if !ok || len(blocks) != 3 {
		t.Fatalf("expected 3 blocks (thinking, text, tool_use), got %+v", out["content"])
	}

	// 2. Streaming translation (zero buffering Anthropic SSE)
	streamBody := `{"model":"deepseek-reasoner","max_tokens":512,"stream":true,"messages":[{"role":"user","content":"Stream weather"}]}`
	sReq := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(streamBody))
	sRec := httptest.NewRecorder()
	h.Messages(sRec, sReq.WithContext(ctx))

	if sRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for streamed /v1/messages, got %d (%s)", sRec.Code, sRec.Body.String())
	}
	sseText := sRec.Body.String()
	for _, expected := range []string{
		"event: message_start",
		`"thinking_delta"`,
		`"text_delta"`,
		`"type":"tool_use"`,
		`"input_json_delta"`,
		`"stop_reason":"tool_use"`,
		"event: message_stop",
	} {
		if !strings.Contains(sseText, expected) {
			t.Errorf("streamed Anthropic SSE missing %q\nfull output:\n%s", expected, sseText)
		}
	}
}
