package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/observability/logger"
	"github.com/betta-labs/bettagate/internal/provider"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

// PipelineChatHandler is the production handler that routes all requests
// through the full 7-step DataPipeline (auth context, PII, routing, provider,
// metrics, deanonymization, usage events).
type PipelineChatHandler struct {
	Pipeline *pipeline.DataPipeline
	Log      *logger.Logger
}

func (h *PipelineChatHandler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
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

	// Extract identity from auth middleware context
	orgID := gwMiddleware.OrgIDFromContext(r.Context())
	if orgID == "" {
		// Fallback for dev / unauthenticated requests
		orgID = "*"
	}
	apiKeyID := gwMiddleware.APIKeyIDFromContext(r.Context())
	appIDStr := gwMiddleware.AppIDFromContext(r.Context())

	var appID *string
	if appIDStr != "" {
		appID = &appIDStr
	}
	var keyIDPtr *string
	if apiKeyID != "" {
		keyIDPtr = &apiKeyID
	}

	pCtx := &pipeline.PipelineContext{
		OrgID:     orgID,
		AppID:     appID,
		APIKeyID:  keyIDPtr,
		RequestID: reqID,
	}

	msgs := make([]provider.ChatMessage, len(body.Messages))
	for i, m := range body.Messages {
		msgs[i] = provider.ChatMessage{Role: m.Role, Content: m.Content}
	}

	preq := &provider.ChatRequest{
		Model:       body.Model,
		Messages:    msgs,
		Temperature: body.Temperature,
		MaxTokens:   body.MaxTokens,
		Stream:      body.Stream,
	}

	if body.Stream {
		h.pipelineStream(w, r, pCtx, preq, body.Model, reqID, start)
		return
	}

	resp, err := h.Pipeline.ExecuteChat(r.Context(), pCtx, preq)
	if err != nil {
		h.logError("pipeline chat failed", logger.String("request_id", reqID), logger.Err(err))
		normalize.WriteGatewayError(w, r, err)
		return
	}

	var choices []map[string]any
	for _, c := range resp.Choices {
		choices = append(choices, map[string]any{
			"index":         c.Index,
			"message":       map[string]any{"role": c.Message.Role, "content": c.Message.Content},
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
	h.logInfo("pipeline chat ok",
		logger.String("request_id", reqID),
		logger.String("model", body.Model),
		logger.Int64("latency_ms", latency),
	)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (h *PipelineChatHandler) pipelineStream(
	w http.ResponseWriter,
	r *http.Request,
	pCtx *pipeline.PipelineContext,
	preq *provider.ChatRequest,
	model, reqID string,
	start time.Time,
) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "streaming not supported", "stream_unsupported")
		return
	}

	ch, err := h.Pipeline.ExecuteChatStream(r.Context(), pCtx, preq)
	if err != nil {
		h.logError("pipeline stream open failed", logger.String("request_id", reqID), logger.Err(err))
		normalize.WriteGatewayError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	id := fmt.Sprintf("chatcmpl-%s", reqID)
	writeSSE := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	}

	for ev := range ch {
		if ev.Err != nil {
			h.logError("stream error event", logger.String("request_id", reqID), logger.Err(ev.Err))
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
				"model":   model,
				"choices": []map[string]any{
					{
						"index":         0,
						"delta":         map[string]any{"content": ev.Content},
						"finish_reason": nil,
					},
				},
			})
		}
	}

	_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()

	h.logInfo("pipeline stream ok",
		logger.String("request_id", reqID),
		logger.String("model", model),
		logger.Int64("latency_ms", time.Since(start).Milliseconds()),
	)
}

func (h *PipelineChatHandler) logError(msg string, fields ...zap.Field) {
	if h.Log != nil {
		h.Log.Error(msg, fields...)
	} else if l := logger.L(); l != nil {
		l.Error(msg, fields...)
	}
}

func (h *PipelineChatHandler) logInfo(msg string, fields ...zap.Field) {
	if h.Log != nil {
		h.Log.Info(msg, fields...)
	} else if l := logger.L(); l != nil {
		l.Info(msg, fields...)
	}
}

type openAIEmbeddingRequest struct {
	Model          string          `json:"model"`
	Input          json.RawMessage `json:"input"`
	EncodingFormat string          `json:"encoding_format,omitempty"`
}

func (h *PipelineChatHandler) Embeddings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
	}

	var body openAIEmbeddingRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	if body.Model == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model is required", "missing_model")
		return
	}

	var inputList []string
	var strInput string
	if err := json.Unmarshal(body.Input, &strInput); err == nil {
		inputList = []string{strInput}
	} else {
		if err := json.Unmarshal(body.Input, &inputList); err != nil || len(inputList) == 0 {
			normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "input must be a non-empty string or array of strings", "invalid_input")
			return
		}
	}

	orgID := gwMiddleware.OrgIDFromContext(r.Context())
	if orgID == "" {
		orgID = "*"
	}
	apiKeyID := gwMiddleware.APIKeyIDFromContext(r.Context())
	appIDStr := gwMiddleware.AppIDFromContext(r.Context())

	var appID *string
	if appIDStr != "" {
		appID = &appIDStr
	}
	var keyIDPtr *string
	if apiKeyID != "" {
		keyIDPtr = &apiKeyID
	}

	pCtx := &pipeline.PipelineContext{
		OrgID:     orgID,
		AppID:     appID,
		APIKeyID:  keyIDPtr,
		RequestID: reqID,
	}

	preq := &provider.EmbeddingRequest{
		Model:          body.Model,
		Input:          inputList,
		EncodingFormat: body.EncodingFormat,
	}

	resp, err := h.Pipeline.ExecuteEmbeddings(r.Context(), pCtx, preq)
	if err != nil {
		h.logError("pipeline embeddings failed", logger.String("request_id", reqID), logger.Err(err))
		normalize.WriteGatewayError(w, r, err)
		return
	}

	latency := time.Since(start).Milliseconds()
	h.logInfo("pipeline embeddings ok",
		logger.String("request_id", reqID),
		logger.String("model", body.Model),
		logger.Int64("latency_ms", latency),
	)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
