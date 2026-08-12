package qianfan

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestChat_EndpointAndResponseContract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("access_token") != "qf-key" {
			t.Errorf("missing access_token: %q", r.URL.Query().Get("access_token"))
		}
		if r.URL.Path != "/rpc/2.0/ai_custom/v1/wenxinworkshop/chat/ernie-4.0" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var payload struct {
			Stream   bool `json:"stream"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.Stream {
			t.Error("non-streaming request must not set stream=true")
		}
		if len(payload.Messages) != 1 || payload.Messages[0].Content != "hello" {
			t.Errorf("messages not forwarded: %+v", payload.Messages)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"asst-1",
			"result":"qianfan reply",
			"is_end":true,
			"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}
		}`))
	}))
	defer srv.Close()

	client := NewClient("prov-qf", "Qianfan", srv.URL, "qf-key")
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "ernie-4.0",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hello"}},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Choices[0].Message.Content != "qianfan reply" {
		t.Errorf("content mismatch: %q", resp.Choices[0].Message.Content)
	}
	if resp.Usage.TotalTokens != 5 {
		t.Errorf("usage mismatch: %+v", resp.Usage)
	}
}

func TestChatStream_EmitsContentAndUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(`data: {"id":"asst-1","result":"hel","is_end":false}` + "\n\n"))
		_, _ = w.Write([]byte(`data: {"id":"asst-1","result":"lo","is_end":true,"usage":{"prompt_tokens":2,"completion_tokens":1,"total_tokens":3}}` + "\n\n"))
	}))
	defer srv.Close()

	client := NewClient("prov-qf", "Qianfan", srv.URL, "qf-key")
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model:    "ernie-4.0",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}

	content := ""
	var usage *provider.Usage
	for ev := range ch {
		content += ev.Content
		if ev.Usage != nil {
			usage = ev.Usage
		}
	}
	if content != "hello" || usage == nil || usage.TotalTokens != 3 {
		t.Errorf("stream mismatch: content=%q usage=%+v", content, usage)
	}
}
