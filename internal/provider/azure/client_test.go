package azure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestChat_EndpointAndAuthContract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-key") != "az-key" {
			t.Errorf("missing api-key header: %q", r.Header.Get("api-key"))
		}
		if !strings.Contains(r.URL.Path, "/openai/deployments/gpt-4o/chat/completions") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("api-version") != "2024-02-01" {
			t.Errorf("missing api-version: %q", r.URL.Query().Get("api-version"))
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
			"id":"chatcmpl-az-1",
			"model":"gpt-4o",
			"choices":[{"index":0,"message":{"role":"assistant","content":"azure reply"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}
		}`))
	}))
	defer srv.Close()

	client := NewClient("prov-az", "Azure", srv.URL+"/", "az-key")
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "gpt-4o",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hello"}},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Choices[0].Message.Content != "azure reply" || resp.Usage.TotalTokens != 5 {
		t.Errorf("response mismatch: %+v / %+v", resp.Choices, resp.Usage)
	}
}

func TestChatStream_EmitsContentAndUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(`data: {"id":"c1","choices":[{"delta":{"role":"assistant","content":"hi"}}]}` + "\n\n"))
		_, _ = w.Write([]byte(`data: {"id":"c1","choices":[],"usage":{"prompt_tokens":2,"completion_tokens":1,"total_tokens":3}}` + "\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	client := NewClient("prov-az", "Azure", srv.URL+"/", "az-key")
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model:    "gpt-4o",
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
	if content != "hi" || usage == nil || usage.TotalTokens != 3 {
		t.Errorf("stream mismatch: content=%q usage=%+v", content, usage)
	}
}

func TestNewClientWithConfig_MetadataAPIVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("api-version"); got != "2025-05-01-preview" {
			t.Errorf("api-version = %q, want 2025-05-01-preview", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"c","model":"gpt-4o","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{}}`))
	}))
	defer srv.Close()

	client, err := NewClientWithConfig(provider.Config{
		ID: "prov-az", Name: "Azure", BaseURL: srv.URL + "/", APIKey: "az-key",
		Metadata: map[string]any{provider.MetadataAPIVersion: "2025-05-01-preview"},
	}, nil)
	if err != nil {
		t.Fatalf("NewClientWithConfig failed: %v", err)
	}
	if _, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "gpt-4o",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
}

func TestNewClientWithConfig_Validation(t *testing.T) {
	if _, err := NewClientWithConfig(provider.Config{APIKey: "az-key"}, nil); err == nil {
		t.Error("expected error for missing base_url")
	}
	if _, err := NewClientWithConfig(provider.Config{BaseURL: "https://x.openai.azure.com/"}, nil); err == nil {
		t.Error("expected error for missing api_key")
	}
}

func TestEmbeddings_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/openai/deployments/text-embedding-3-small/embeddings") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var payload struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if len(payload.Input) != 1 || payload.Input[0] != "text" {
			t.Errorf("input not forwarded: %+v", payload.Input)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"object":"embedding","embedding":[0.1,0.2],"index":0}],"model":"text-embedding-3-small","usage":{"prompt_tokens":1,"total_tokens":1}}`))
	}))
	defer srv.Close()

	client := NewClient("prov-az", "Azure", srv.URL+"/", "az-key")
	resp, err := client.Embeddings(context.Background(), &provider.EmbeddingRequest{
		Model: "text-embedding-3-small",
		Input: []string{"text"},
	})
	if err != nil {
		t.Fatalf("Embeddings failed: %v", err)
	}
	if len(resp.Data) != 1 || len(resp.Data[0].Embedding) != 2 {
		t.Errorf("embedding data mismatch: %+v", resp.Data)
	}
}
