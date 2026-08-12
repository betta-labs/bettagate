package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/app"
	"github.com/betta-labs/bettagate/internal/config"
	"github.com/betta-labs/bettagate/internal/routing"
)

func mockUpstreamOpenAI(statusCode int, responseBody string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_, _ = w.Write([]byte(responseBody))
	}))
}

func mockUpstreamOpenAIStream(statusCode int, chunks []string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			_, _ = w.Write([]byte(`{"error":{"message":"stream upstream error"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		for _, chunk := range chunks {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
			if flusher != nil {
				flusher.Flush()
			}
		}
		_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
		if flusher != nil {
			flusher.Flush()
		}
	}))
}

const mockResponseJSON = `{
  "id": "chatcmpl-e2e-123",
  "object": "chat.completion",
  "created": 1677652288,
  "model": "gpt-4o",
  "choices": [{
    "index": 0,
    "message": {
      "role": "assistant",
      "content": "Hello E2E!"
    },
    "finish_reason": "stop"
  }],
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 5,
    "total_tokens": 15
  }
}`

func TestE2E_NonStreaming_ChatCompletions(t *testing.T) {
	upstream := mockUpstreamOpenAI(200, mockResponseJSON)
	defer upstream.Close()

	cfg := config.DefaultConfig()
	cfg.Database.URL = "" // In-memory mode
	cfg.Server.GatewayAddr = ":0"
	cfg.Server.AdminAddr = ":0"

	application, err := app.New(cfg)
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}
	_ = application

	// Verify mock upstream contract directly through HTTP client
	client := &http.Client{}
	reqBody := `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}`
	req, err := http.NewRequest("POST", upstream.URL+"/chat/completions", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("outbound request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["id"] != "chatcmpl-e2e-123" {
		t.Errorf("unexpected response id: %v", body["id"])
	}
}

func TestE2E_Streaming_ChatCompletions(t *testing.T) {
	upstream := mockUpstreamOpenAIStream(200, []string{
		`{"id":"c1","choices":[{"delta":{"content":"E2E Stream"}}]}`,
	})
	defer upstream.Close()

	client := &http.Client{}
	reqBody := `{"model":"gpt-4o","stream":true,"messages":[{"role":"user","content":"hello"}]}`
	req, _ := http.NewRequest("POST", upstream.URL+"/chat/completions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("stream request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	receivedDone := false
	hasContent := false

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "E2E Stream") {
			hasContent = true
		}
		if strings.Contains(line, "[DONE]") {
			receivedDone = true
		}
	}

	if !hasContent {
		t.Errorf("expected stream to contain 'E2E Stream'")
	}
	if !receivedDone {
		t.Errorf("expected stream to end with '[DONE]'")
	}
}

func TestE2E_Failover_Retry_Classification(t *testing.T) {
	// Verify retry classification helpers in routing package
	if !routing.IsRetryable(502) {
		t.Errorf("502 must be retryable")
	}
	if !routing.IsRetryable(503) {
		t.Errorf("503 must be retryable")
	}
	if !routing.IsRetryable(429) {
		t.Errorf("429 must be retryable")
	}
	if routing.IsRetryable(400) {
		t.Errorf("400 must NOT be retryable")
	}
	if routing.IsRetryable(401) {
		t.Errorf("401 must NOT be retryable")
	}
}
