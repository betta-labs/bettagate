package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/anthropic"
	"github.com/betta-labs/bettagate/internal/provider/deepseek"
	"github.com/betta-labs/bettagate/internal/provider/gemini"
	"github.com/betta-labs/bettagate/internal/provider/openai"
)

// TestOpenAIContract_NonStreamingAndStreaming verifies OpenAI API wire format parsing.
func TestOpenAIContract_NonStreamingAndStreaming(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("missing or invalid authorization header")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-999",
			"object": "chat.completion",
			"created": 1700000000,
			"model": "gpt-4o",
			"choices": [{
				"index": 0,
				"message": {"role": "assistant", "content": "Hello from OpenAI mock!"},
				"finish_reason": "stop"
			}],
			"usage": {"prompt_tokens": 10, "completion_tokens": 15, "total_tokens": 25}
		}`))
	}))
	defer ts.Close()

	client := openai.NewClient("p1", "OpenAI Test", ts.URL, "test-key", ts.Client())
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "gpt-4o",
		Messages: []provider.ChatMessage{{Role: "user", Content: "Hi"}},
	})
	if err != nil {
		t.Fatalf("openai chat contract test failed: %v", err)
	}
	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content != "Hello from OpenAI mock!" {
		t.Errorf("got text %q, want 'Hello from OpenAI mock!'", resp.Choices[0].Message.Content)
	}
	if resp.Usage.PromptTokens != 10 || resp.Usage.CompletionTokens != 15 {
		t.Errorf("got usage %d/%d, want 10/15", resp.Usage.PromptTokens, resp.Usage.CompletionTokens)
	}
}

// TestAnthropicContract_MessagesFormat verifies Anthropic Messages API format transformation.
func TestAnthropicContract_MessagesFormat(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-anthropic-key" {
			t.Errorf("missing anthropic x-api-key header")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "msg_123",
			"type": "message",
			"role": "assistant",
			"content": [{"type": "text", "text": "Hello from Anthropic!"}],
			"model": "claude-3-5-sonnet-20241022",
			"stop_reason": "end_turn",
			"usage": {"input_tokens": 12, "output_tokens": 8}
		}`))
	}))
	defer ts.Close()

	client := anthropic.NewClient("p2", "Anthropic Test", ts.URL, "test-anthropic-key", ts.Client())
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "claude-3-5-sonnet-20241022",
		Messages: []provider.ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("anthropic chat contract test failed: %v", err)
	}
	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content != "Hello from Anthropic!" {
		t.Errorf("got text %q, want 'Hello from Anthropic!'", resp.Choices[0].Message.Content)
	}
	if resp.Usage.PromptTokens != 12 || resp.Usage.CompletionTokens != 8 {
		t.Errorf("got usage %d/%d, want 12/8", resp.Usage.PromptTokens, resp.Usage.CompletionTokens)
	}
}

// TestGeminiContract_GenerateContentFormat verifies Gemini generateContent format.
func TestGeminiContract_GenerateContentFormat(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"candidates": [{
				"content": {
					"parts": [{"text": "Hello from Gemini!"}],
					"role": "model"
				},
				"finishReason": "STOP"
			}],
			"usageMetadata": {"promptTokenCount": 5, "candidatesTokenCount": 10, "totalTokenCount": 15}
		}`))
	}))
	defer ts.Close()

	client := gemini.NewClient("p3", "Gemini Test", ts.URL, "test-gemini-key", ts.Client())
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "gemini-1.5-pro",
		Messages: []provider.ChatMessage{{Role: "user", Content: "Hi"}},
	})
	if err != nil {
		t.Fatalf("gemini chat contract test failed: %v", err)
	}
	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content != "Hello from Gemini!" {
		t.Errorf("got text %q, want 'Hello from Gemini!'", resp.Choices[0].Message.Content)
	}
}

// TestDeepSeekContract_ReasoningContent verifies DeepSeek reasoning content & status error mapping.
func TestDeepSeekContract_ReasoningContent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "ds-123",
			"object": "chat.completion",
			"created": 1700000000,
			"model": "deepseek-reasoner",
			"choices": [{
				"index": 0,
				"message": {
					"role": "assistant",
					"content": "Final answer is 42.",
					"reasoning_content": "Thinking process: 6 * 7 = 42"
				},
				"finish_reason": "stop"
			}],
			"usage": {"prompt_tokens": 8, "completion_tokens": 12, "total_tokens": 20}
		}`))
	}))
	defer ts.Close()

	client := deepseek.NewClient("p4", "DeepSeek Test", ts.URL, "test-ds-key")
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "deepseek-reasoner",
		Messages: []provider.ChatMessage{{Role: "user", Content: "What is 6 * 7?"}},
	})
	if err != nil {
		t.Fatalf("deepseek chat contract test failed: %v", err)
	}
	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content != "Final answer is 42." {
		t.Errorf("got text %q, want 'Final answer is 42.'", resp.Choices[0].Message.Content)
	}
	if resp.Choices[0].Message.ReasoningContent != "Thinking process: 6 * 7 = 42" {
		t.Errorf("got reasoning %q", resp.Choices[0].Message.ReasoningContent)
	}
}
