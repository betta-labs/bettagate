package deepseek

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

func TestChat_NonStreaming_WithReasoning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ds-key" {
			t.Errorf("unexpected auth header: %q", r.Header.Get("Authorization"))
		}
		var payload struct {
			Model    string `json:"model"`
			Stream   bool   `json:"stream"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.Model != "deepseek-chat" {
			t.Errorf("expected model deepseek-chat, got %q", payload.Model)
		}
		if payload.Stream {
			t.Error("non-streaming request must not set stream=true")
		}
		if len(payload.Messages) != 1 || payload.Messages[0].Content != "hello" {
			t.Errorf("messages not forwarded: %+v", payload.Messages)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-ds-1",
			"model":"deepseek-chat",
			"choices":[{
				"index":0,
				"message":{
					"role":"assistant",
					"content":"answer",
					"reasoning_content":"thinking..."
				},
				"finish_reason":"stop"
			}],
			"usage":{"prompt_tokens":4,"completion_tokens":2,"total_tokens":6}
		}`))
	}))
	defer srv.Close()

	client := NewClient("prov-ds", "DeepSeek", srv.URL, "ds-key")
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model: "deepseek-chat",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "hello"},
		},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Choices[0].Message.Content != "answer" {
		t.Errorf("content mismatch: %q", resp.Choices[0].Message.Content)
	}
	if resp.Choices[0].Message.ReasoningContent != "thinking..." {
		t.Errorf("reasoning content lost: %q", resp.Choices[0].Message.ReasoningContent)
	}
	if resp.Usage.TotalTokens != 6 {
		t.Errorf("usage mismatch: %+v", resp.Usage)
	}
}

func TestChatStream_EmitsReasoningAndUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(`data: {"id":"c1","choices":[{"delta":{"role":"assistant","reasoning_content":"think "}}]}` + "\n\n"))
		_, _ = w.Write([]byte(`data: {"id":"c1","choices":[{"delta":{"content":"hi"}}]}` + "\n\n"))
		_, _ = w.Write([]byte(`data: {"id":"c1","choices":[],"usage":{"prompt_tokens":3,"completion_tokens":1,"total_tokens":4}}` + "\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	client := NewClient("prov-ds", "DeepSeek", srv.URL, "ds-key")
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model: "deepseek-chat",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "hi"},
		},
	})
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}

	var gotReasoning, gotContent string
	var gotUsage *provider.Usage
	for ev := range ch {
		if ev.ReasoningContent != "" {
			gotReasoning += ev.ReasoningContent
		}
		if ev.Content != "" {
			gotContent += ev.Content
		}
		if ev.Usage != nil {
			gotUsage = ev.Usage
		}
	}
	if gotReasoning != "think " {
		t.Errorf("reasoning deltas lost: %q", gotReasoning)
	}
	if gotContent != "hi" {
		t.Errorf("content deltas lost: %q", gotContent)
	}
	if gotUsage == nil || gotUsage.TotalTokens != 4 {
		t.Errorf("usage not emitted: %+v", gotUsage)
	}
}

func TestChat_ErrorMapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"rate limited"}}`))
	}))
	defer srv.Close()

	client := NewClient("prov-ds", "DeepSeek", srv.URL, "ds-key")
	_, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "deepseek-chat",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	})
	gwErr, ok := err.(*normalize.GatewayError)
	if !ok {
		t.Fatalf("expected *GatewayError, got %T: %v", err, err)
	}
	if gwErr.HTTPStatus != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", gwErr.HTTPStatus)
	}
}
