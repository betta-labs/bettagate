package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

func TestOpenAIChatSuccess(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-api-key" {
			t.Errorf("expected Authorization header Bearer test-api-key, got %s", r.Header.Get("Authorization"))
		}

		var reqPayload map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&reqPayload)

		if reqPayload["model"] != "gpt-4o-2024-08-06" {
			t.Errorf("expected model to be mapped to upstream gpt-4o-2024-08-06, got %v", reqPayload["model"])
		}

		resp := provider.ChatResponse{
			ID:    "chatcmpl-test-123",
			Model: "gpt-4o-2024-08-06",
			Choices: []provider.Choice{
				{
					Index: 0,
					Message: provider.ChatMessage{
						Role:    "assistant",
						Content: "Hello! How can I help you?",
					},
					FinishReason: "stop",
				},
			},
			Usage: provider.Usage{
				PromptTokens:     15,
				CompletionTokens: 8,
				TotalTokens:      23,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	client := NewClient("prov-1", "OpenAI Primary", mockServer.URL, "test-api-key", nil)

	req := &provider.ChatRequest{
		Model:         "gpt-4o",
		UpstreamModel: "gpt-4o-2024-08-06",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Hello"},
		},
	}

	resp, err := client.Chat(context.Background(), req)
	if err != nil {
		t.Fatalf("failed to call Chat: %v", err)
	}

	if resp.ID != "chatcmpl-test-123" {
		t.Errorf("expected ID chatcmpl-test-123, got %s", resp.ID)
	}

	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content != "Hello! How can I help you?" {
		t.Errorf("content mismatch, got: %v", resp.Choices)
	}

	if resp.Usage.TotalTokens != 23 {
		t.Errorf("expected total tokens 23, got %d", resp.Usage.TotalTokens)
	}
}

func TestOpenAIChatStreamWithUsageInjection(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqPayload map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&reqPayload)

		// Verify stream_options: {include_usage: true} is auto-injected
		streamOpts, ok := reqPayload["stream_options"].(map[string]interface{})
		if !ok || streamOpts["include_usage"] != true {
			t.Errorf("expected stream_options.include_usage = true in payload, got %v", reqPayload["stream_options"])
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		// SSE chunk 1
		_, _ = w.Write([]byte("data: {\"id\":\"chatcmpl-stream-1\",\"choices\":[{\"delta\":{\"role\":\"assistant\",\"content\":\"Hi\"}}]}\n\n"))
		// SSE chunk 2 (Usage chunk)
		_, _ = w.Write([]byte("data: {\"id\":\"chatcmpl-stream-1\",\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5,\"total_tokens\":15}}\n\n"))
		// SSE chunk 3 (Done)
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer mockServer.Close()

	client := NewClient("prov-1", "OpenAI Stream Test", mockServer.URL, "test-api-key", nil)

	req := &provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Hi"},
		},
		Stream: true,
	}

	eventsChan, err := client.ChatStream(context.Background(), req)
	if err != nil {
		t.Fatalf("failed to start ChatStream: %v", err)
	}

	var events []provider.StreamEvent
	for ev := range eventsChan {
		events = append(events, ev)
	}

	if len(events) == 0 {
		t.Fatalf("expected stream events, got empty")
	}

	// Verify content delta
	var fullText string
	var finalUsage *provider.Usage
	for _, ev := range events {
		fullText += ev.Content
		if ev.Usage != nil {
			finalUsage = ev.Usage
		}
	}

	if fullText != "Hi" {
		t.Errorf("expected fullText Hi, got %s", fullText)
	}

	if finalUsage == nil || finalUsage.TotalTokens != 15 {
		t.Errorf("expected finalUsage TotalTokens 15, got %v", finalUsage)
	}
}

func TestOpenAIErrorNormalization(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"Rate limit reached for gpt-4o","type":"requests","code":"rate_limit_exceeded"}}`))
	}))
	defer mockServer.Close()

	client := NewClient("prov-1", "OpenAI Error Test", mockServer.URL, "test-api-key", nil)

	req := &provider.ChatRequest{Model: "gpt-4o"}
	_, err := client.Chat(context.Background(), req)
	if err == nil {
		t.Fatalf("expected error on 429 response, got nil")
	}

	var gwErr *normalize.GatewayError
	if !errors.As(err, &gwErr) {
		t.Fatalf("expected error to wrap *normalize.GatewayError, got %T: %v", err, err)
	}

	if gwErr.HTTPStatus != http.StatusTooManyRequests {
		t.Errorf("expected status 429, got %d", gwErr.HTTPStatus)
	}

	if gwErr.Code != "rate_limit_exceeded" {
		t.Errorf("expected code rate_limit_exceeded, got %s", gwErr.Code)
	}

	if !strings.Contains(gwErr.Message, "Rate limit reached") {
		t.Errorf("expected error message to contain 'Rate limit reached', got %s", gwErr.Message)
	}
}
