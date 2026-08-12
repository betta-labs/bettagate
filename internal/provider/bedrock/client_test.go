package bedrock

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestChat_ConverseContract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ak" {
			t.Errorf("unexpected auth header: %q", r.Header.Get("Authorization"))
		}
		if r.URL.Path != "/model/amazon.nova-micro-v1:0/converse" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var payload struct {
			Messages []struct {
				Role    string `json:"role"`
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"messages"`
			Config map[string]any `json:"inferenceConfig"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if len(payload.Messages) != 1 || payload.Messages[0].Content[0].Text != "hello" {
			t.Errorf("messages not forwarded: %+v", payload.Messages)
		}
		if payload.Config["temperature"] != 0.7 {
			t.Errorf("temperature not forwarded: %+v", payload.Config)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"output":{"message":{"role":"assistant","content":[{"text":"bedrock reply"}]}},
			"usage":{"inputTokens":3,"outputTokens":2,"totalTokens":5},
			"stopReason":"end_turn"
		}`))
	}))
	defer srv.Close()

	temp := 0.7
	client := NewClient("prov-br", "Bedrock", srv.URL, "ak")
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:       "amazon.nova-micro-v1:0",
		Messages:    []provider.ChatMessage{{Role: "user", Content: "hello"}},
		Temperature: &temp,
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Choices[0].Message.Content != "bedrock reply" {
		t.Errorf("content mismatch: %q", resp.Choices[0].Message.Content)
	}
	if resp.Usage.TotalTokens != 5 {
		t.Errorf("usage mismatch: %+v", resp.Usage)
	}
}

func TestChatStream_FallsBackToSingleEvent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"output":{"message":{"role":"assistant","content":[{"text":"stream fallback"}]}},
			"usage":{"inputTokens":1,"outputTokens":1,"totalTokens":2},
			"stopReason":"end_turn"
		}`))
	}))
	defer srv.Close()

	client := NewClient("prov-br", "Bedrock", srv.URL, "ak")
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model:    "amazon.nova-micro-v1:0",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}

	events := 0
	for ev := range ch {
		events++
		if ev.Content != "stream fallback" {
			t.Errorf("unexpected content: %q", ev.Content)
		}
		if ev.Usage == nil || ev.Usage.TotalTokens != 2 {
			t.Errorf("usage missing: %+v", ev.Usage)
		}
	}
	if events != 1 {
		t.Errorf("expected 1 fallback event, got %d", events)
	}
}
