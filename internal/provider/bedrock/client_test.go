package bedrock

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

func TestChatStream_ConverseStreamEvents(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/model/amazon.nova-micro-v1:0/converse-stream" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-amz-date") == "" {
			t.Error("missing x-amz-date — request was not SigV4 signed")
		}
		if !strings.Contains(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256") {
			t.Errorf("missing SigV4 authorization header: %q", r.Header.Get("Authorization"))
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		events := []string{
			`{"type":"messageStart","role":"assistant"}`,
			`{"type":"contentBlockStart","contentBlockIndex":0,"start":{"toolUse":{"toolUseId":"tool_1","name":"get_weather"}}}`,
			`{"type":"contentBlockDelta","contentBlockIndex":0,"delta":{"toolUse":{"toolUseId":"tool_1","input":{"city":"Shanghai"}}}}`,
			`{"type":"contentBlockStop","contentBlockIndex":0}`,
			`{"type":"messageStop","stopReason":"tool_use"}`,
			`{"type":"metadata","usage":{"inputTokens":10,"outputTokens":5,"totalTokens":15}}`,
		}
		for _, ev := range events {
			_, _ = fmt.Fprintf(w, "%s\n", ev)
		}
	}))
	defer srv.Close()

	client := NewClient("prov-br", "Bedrock", srv.URL, "ak:sk")
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model:    "amazon.nova-micro-v1:0",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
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

	if gotToolCall == nil || gotToolCall.ID != "tool_1" || gotToolCall.Function.Name != "get_weather" {
		t.Errorf("expected tool_use event, got %+v", gotToolCall)
	}
	if gotToolCall != nil && !strings.Contains(gotToolCall.Function.Arguments, "Shanghai") {
		t.Errorf("tool input not forwarded: %q", gotToolCall.Function.Arguments)
	}
	if gotFinish != "tool_calls" {
		t.Errorf("expected finish_reason tool_calls, got %q", gotFinish)
	}
	if gotUsage == nil || gotUsage.TotalTokens != 15 {
		t.Errorf("expected usage from metadata event, got %+v", gotUsage)
	}
}

func TestNewClientWithConfig_MetadataRegion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/model/amazon.nova-micro-v1:0/converse" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		auth := r.Header.Get("Authorization")
		if !strings.Contains(auth, "AWS4-HMAC-SHA256") {
			t.Errorf("missing SigV4 authorization header: %q", auth)
		}
		// The credential scope embeds the region; it must come from metadata.
		if !strings.Contains(auth, "ap-southeast-1") {
			t.Errorf("SigV4 scope missing metadata region: %q", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"output":{"message":{"role":"assistant","content":[{"text":"ok"}]}},"usage":{},"stopReason":"end_turn"}`))
	}))
	defer srv.Close()

	client, err := NewClientWithConfig(provider.Config{
		ID: "prov-br", Name: "Bedrock", BaseURL: srv.URL, APIKey: "ak:sk",
		Metadata: map[string]any{provider.MetadataRegion: "ap-southeast-1"},
	}, nil)
	if err != nil {
		t.Fatalf("NewClientWithConfig failed: %v", err)
	}
	if _, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "amazon.nova-micro-v1:0",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
}

func TestNewClientWithConfig_Validation(t *testing.T) {
	if _, err := NewClientWithConfig(provider.Config{BaseURL: "us-east-1", APIKey: "AKIA123"}, nil); err == nil {
		t.Error("expected error for bare access key (missing secret key)")
	}
	if _, err := NewClientWithConfig(provider.Config{BaseURL: "us-east-1", APIKey: "ak:sk"}, nil); err != nil {
		t.Errorf("expected valid ak:sk to pass, got %v", err)
	}
}

func TestChatStream_TextDeltas(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"type":"contentBlockDelta","contentBlockIndex":0,"delta":{"text":"Hel"}}`+"\n")
		_, _ = fmt.Fprintf(w, `{"type":"contentBlockDelta","contentBlockIndex":0,"delta":{"text":"lo"}}`+"\n")
		_, _ = fmt.Fprintf(w, `{"type":"messageStop","stopReason":"end_turn"}`+"\n")
	}))
	defer srv.Close()

	client := NewClient("prov-br", "Bedrock", srv.URL, "ak:sk")
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model:    "amazon.nova-micro-v1:0",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}

	content := ""
	var finish string
	for ev := range ch {
		content += ev.Content
		if ev.FinishReason != "" {
			finish = ev.FinishReason
		}
		if ev.Err != nil {
			t.Fatalf("unexpected stream error: %v", ev.Err)
		}
	}
	if content != "Hello" {
		t.Errorf("text deltas mismatch: %q", content)
	}
	if finish != "stop" {
		t.Errorf("expected finish_reason stop, got %q", finish)
	}
}
