package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/observability"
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

const bettaGateHeaderPrefix = "X-BettaGate-"
const bettaGateHeaderPrefixLower = "x-bettagate-"

// extractRouteMetadata reads X-BettaGate-* request headers into routing
// attributes (e.g. X-BettaGate-Tier: gold -> {"tier": "gold"}) used by
// conditional routing / canary rules.
func extractRouteMetadata(r *http.Request) map[string]string {
	var meta map[string]string
	for name, values := range r.Header {
		if len(values) == 0 {
			continue
		}
		// Go canonicalizes header keys (X-BettaGate-Tier -> X-Bettagate-Tier),
		// so match case-insensitively.
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, bettaGateHeaderPrefixLower) {
			key := strings.TrimPrefix(lower, bettaGateHeaderPrefixLower)
			if meta == nil {
				meta = make(map[string]string)
			}
			meta[key] = values[0]
		} else if lower == "x-bettatag" {
			if meta == nil {
				meta = make(map[string]string)
			}
			meta["tag"] = values[0]
		}
	}
	return meta
}

func buildPipelineContext(r *http.Request, reqID, reqUser string) *pipeline.PipelineContext {
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
	}
	orgID := gwMiddleware.OrgIDFromContext(r.Context())
	if orgID == "" {
		// Fallback for dev / unauthenticated requests
		orgID = "*"
	}
	apiKeyID := gwMiddleware.APIKeyIDFromContext(r.Context())
	appIDStr := gwMiddleware.AppIDFromContext(r.Context())
	projectIDStr := gwMiddleware.ProjectIDFromContext(r.Context())
	apiKey := gwMiddleware.APIKeyFromContext(r.Context())

	var appID, projectID, keyIDPtr, userIDPtr *string
	if appIDStr != "" {
		appID = &appIDStr
	}
	if projectIDStr != "" {
		projectID = &projectIDStr
	}
	if apiKeyID != "" {
		keyIDPtr = &apiKeyID
	}
	userVal := strings.TrimSpace(r.Header.Get("X-BettaGate-User-ID"))
	if userVal == "" {
		userVal = strings.TrimSpace(reqUser)
	}
	if userVal != "" {
		userIDPtr = &userVal
	}

	headers := make(map[string]string)
	for name, values := range r.Header {
		if len(values) == 0 {
			continue
		}
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, "x-betta-") || strings.HasPrefix(lower, bettaGateHeaderPrefixLower) {
			headers[lower] = values[0]
		}
	}

	return &pipeline.PipelineContext{
		OrgID:     orgID,
		ProjectID: projectID,
		AppID:     appID,
		APIKeyID:  keyIDPtr,
		UserID:    userIDPtr,
		APIKey:    apiKey,
		RequestID: reqID,
		Headers:   headers,
		Metadata:  extractRouteMetadata(r),
	}
}

func (h *PipelineChatHandler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
	}
	ctx, _ := observability.ExtractTraceContext(r.Context(), r)
	ctx, _ = observability.StartSpan(ctx, "gateway.chat_completions")
	defer observability.EndSpan(ctx)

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

	pCtx := buildPipelineContext(r, reqID, body.User)

	preq := body.toProviderRequest()
	if preq.Stream {
		h.pipelineStream(ctx, w, r, pCtx, preq, body.Model, reqID, start)
		return
	}

	resp, err := h.Pipeline.ExecuteChat(ctx, pCtx, preq)
	if err != nil {
		h.logError("pipeline chat failed", logger.String("request_id", reqID), logger.Err(err))
		normalize.WriteGatewayError(w, r, err)
		return
	}

	var choices []map[string]any
	for _, c := range resp.Choices {
		msg := map[string]any{"role": c.Message.Role, "content": c.Message.Content}
		if len(c.Message.ToolCalls) > 0 {
			msg["tool_calls"] = c.Message.ToolCalls
		}
		if c.Message.ReasoningContent != "" {
			msg["reasoning_content"] = c.Message.ReasoningContent
		}
		choices = append(choices, map[string]any{
			"index":         c.Index,
			"message":       msg,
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
	ctx context.Context,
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

	ch, err := h.Pipeline.ExecuteChatStream(ctx, pCtx, preq)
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

		// Build a delta payload from normalized event fields. Only include
		// non-empty fields so we don't emit empty deltas that confuse clients.
		delta := map[string]any{}
		if ev.Role != "" {
			delta["role"] = ev.Role
		}
		if ev.Content != "" {
			delta["content"] = ev.Content
		}
		if ev.ReasoningContent != "" {
			delta["reasoning_content"] = ev.ReasoningContent
		}
		if len(ev.ToolCalls) > 0 {
			delta["tool_calls"] = ev.ToolCalls
		}

		if len(delta) == 0 && ev.FinishReason == "" {
			continue
		}

		choice := map[string]any{
			"index":         0,
			"delta":         delta,
			"finish_reason": nil,
		}
		if ev.FinishReason != "" {
			choice["finish_reason"] = ev.FinishReason
		}

		writeSSE(map[string]any{
			"id":      id,
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   model,
			"choices": []map[string]any{choice},
		})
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
	ctx, _ := observability.ExtractTraceContext(r.Context(), r)
	ctx, _ = observability.StartSpan(ctx, "gateway.embeddings")
	defer observability.EndSpan(ctx)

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

	pCtx := buildPipelineContext(r, reqID, "")

	preq := &provider.EmbeddingRequest{
		Model:          body.Model,
		Input:          inputList,
		EncodingFormat: body.EncodingFormat,
	}

	resp, err := h.Pipeline.ExecuteEmbeddings(ctx, pCtx, preq)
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

type rerankRequest struct {
	Model     string   `json:"model"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	TopN      int      `json:"top_n,omitempty"`
}

func (h *PipelineChatHandler) Rerank(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
	}
	ctx, _ := observability.ExtractTraceContext(r.Context(), r)
	ctx, _ = observability.StartSpan(ctx, "gateway.rerank")
	defer observability.EndSpan(ctx)

	var body rerankRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}

	if body.Model == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model is required", "missing_model")
		return
	}

	pCtx := buildPipelineContext(r, reqID, "")

	preq := &provider.RerankRequest{
		Model:     body.Model,
		Query:     body.Query,
		Documents: body.Documents,
		TopN:      body.TopN,
	}

	resp, err := h.Pipeline.ExecuteRerank(ctx, pCtx, preq)
	if err != nil {
		h.logError("pipeline rerank failed", logger.String("request_id", reqID), logger.Err(err))
		normalize.WriteGatewayError(w, r, err)
		return
	}

	latency := time.Since(start).Milliseconds()
	h.logInfo("pipeline rerank ok",
		logger.String("request_id", reqID),
		logger.String("model", body.Model),
		logger.Int64("latency_ms", latency),
	)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
