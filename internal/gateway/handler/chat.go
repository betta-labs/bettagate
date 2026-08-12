package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/observability/logger"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/go-chi/chi/v5/middleware"
)

type ChatHandler struct {
	Provider provider.Provider
	Log      *logger.Logger
}

type openAIChatRequest struct {
	Model       string              `json:"model"`
	Messages    []openAIChatMessage `json:"messages"`
	Temperature *float64            `json:"temperature,omitempty"`
	MaxTokens   *int                `json:"max_tokens,omitempty"`
	Stream      bool                `json:"stream,omitempty"`
}

type openAIChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (h *ChatHandler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = middleware.GetReqID(r.Context())
	}

	var body openAIChatRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if body.Model == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model is required", "missing_model")
		return
	}
	if len(body.Messages) == 0 {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "messages is required", "missing_messages")
		return
	}

	if body.Stream {
		h.streamChatCompletions(w, r, &body, reqID, start)
		return
	}

	msgs := make([]provider.ChatMessage, 0, len(body.Messages))
	for _, m := range body.Messages {
		msgs = append(msgs, provider.ChatMessage{Role: m.Role, Content: m.Content})
	}

	preq := &provider.ChatRequest{
		Model:       body.Model,
		Messages:    msgs,
		Temperature: body.Temperature,
		MaxTokens:   body.MaxTokens,
		Stream:      false,
	}

	resp, err := h.Provider.Chat(r.Context(), preq)
	if err != nil {
		h.Log.Error("chat failed",
			logger.String("request_id", reqID),
			logger.Err(err),
		)
		normalize.WriteGatewayError(w, r, err)
		return
	}

	var choices []map[string]any
	for _, c := range resp.Choices {
		choices = append(choices, map[string]any{
			"index": c.Index,
			"message": map[string]any{
				"role":    c.Message.Role,
				"content": c.Message.Content,
			},
			"finish_reason": c.FinishReason,
		})
	}

	out := map[string]any{
		"id":      resp.ID,
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   resp.Model,
		"choices": choices,
		"usage": map[string]any{
			"prompt_tokens":     resp.Usage.PromptTokens,
			"completion_tokens": resp.Usage.CompletionTokens,
			"total_tokens":      resp.Usage.TotalTokens,
		},
	}

	latency := time.Since(start).Milliseconds()
	h.Log.Info("chat ok",
		logger.String("request_id", reqID),
		logger.String("model", body.Model),
		logger.String("provider", h.Provider.Name()),
		logger.Int64("latency_ms", latency),
	)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (h *ChatHandler) streamChatCompletions(
	w http.ResponseWriter,
	r *http.Request,
	body *openAIChatRequest,
	reqID string,
	start time.Time,
) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "streaming not supported", "stream_unsupported")
		return
	}

	msgs := make([]provider.ChatMessage, 0, len(body.Messages))
	for _, m := range body.Messages {
		msgs = append(msgs, provider.ChatMessage{Role: m.Role, Content: m.Content})
	}
	preq := &provider.ChatRequest{
		Model:       body.Model,
		Messages:    msgs,
		Temperature: body.Temperature,
		MaxTokens:   body.MaxTokens,
		Stream:      true,
	}

	ch, err := h.Provider.ChatStream(r.Context(), preq)
	if err != nil {
		h.Log.Error("stream open failed", logger.String("request_id", reqID), logger.Err(err))
		normalize.WriteGatewayError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	id := "chatcmpl-stream"
	writeSSE := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	}

	for ev := range ch {
		if ev.Err != nil {
			h.Log.Error("stream error", logger.String("request_id", reqID), logger.Err(ev.Err))
			break
		}

		if len(ev.RawChunk) > 0 {
			_, _ = w.Write(ev.RawChunk)
			if !bytesHasNewline(ev.RawChunk) {
				_, _ = w.Write([]byte("\n\n"))
			}
			flusher.Flush()
			continue
		}

		if ev.Content != "" {
			writeSSE(map[string]any{
				"id":      id,
				"object":  "chat.completion.chunk",
				"created": time.Now().Unix(),
				"model":   body.Model,
				"choices": []map[string]any{
					{
						"index": 0,
						"delta": map[string]any{
							"content": ev.Content,
						},
						"finish_reason": nil,
					},
				},
			})
		}
	}

	_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()

	h.Log.Info("chat stream ok",
		logger.String("request_id", reqID),
		logger.String("model", body.Model),
		logger.String("provider", h.Provider.Name()),
		logger.Int64("latency_ms", time.Since(start).Milliseconds()),
	)
}

func bytesHasNewline(b []byte) bool {
	return len(b) >= 2 && b[len(b)-1] == '\n' && b[len(b)-2] == '\n'
}
