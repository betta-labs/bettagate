package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/provider"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

type anthropicMessagesBody struct {
	Model         string              `json:"model"`
	System        json.RawMessage     `json:"system,omitempty"`
	Messages      []anthropicMsgItem  `json:"messages"`
	Tools         []anthropicToolItem `json:"tools,omitempty"`
	ToolChoice    json.RawMessage     `json:"tool_choice,omitempty"`
	MaxTokens     *int                `json:"max_tokens,omitempty"`
	Temperature   *float64            `json:"temperature,omitempty"`
	TopP          *float64            `json:"top_p,omitempty"`
	TopK          *int                `json:"top_k,omitempty"`
	StopSequences []string            `json:"stop_sequences,omitempty"`
	Stream        bool                `json:"stream,omitempty"`
	Metadata      *struct {
		UserID string `json:"user_id,omitempty"`
	} `json:"metadata,omitempty"`
}

type anthropicMsgItem struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type anthropicBlockItem struct {
	Type   string `json:"type"`
	Text   string `json:"text,omitempty"`
	Source *struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type,omitempty"`
		Data      string `json:"data,omitempty"`
		URL       string `json:"url,omitempty"`
	} `json:"source,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	Thinking  string          `json:"thinking,omitempty"`
}

type anthropicToolItem struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"input_schema,omitempty"`
}

// parseAnthropicMessagesRequest translates an Anthropic /v1/messages JSON payload
// into BettaGate's unified provider.ChatRequest so non-Anthropic upstreams
// (DeepSeek, OpenAI, Qwen, Ollama, Azure, etc.) can power Coding Agents like Claude Code.
func parseAnthropicMessagesRequest(raw []byte) (*provider.ChatRequest, string, error) {
	var body anthropicMessagesBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", fmt.Errorf("invalid JSON body: %w", err)
	}
	if strings.TrimSpace(body.Model) == "" {
		return nil, "", fmt.Errorf("model is required")
	}

	var msgs []provider.ChatMessage
	if sysText := extractAnthropicSystem(body.System); sysText != "" {
		msgs = append(msgs, provider.ChatMessage{
			Role:    "system",
			Content: sysText,
		})
	}

	for _, m := range body.Messages {
		converted := convertAnthropicMessage(m)
		msgs = append(msgs, converted...)
	}

	var tools []provider.Tool
	for _, t := range body.Tools {
		if t.Name == "" {
			continue
		}
		tools = append(tools, provider.Tool{
			Type: "function",
			Function: provider.FunctionDefinition{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.InputSchema,
			},
		})
	}

	var userID string
	if body.Metadata != nil {
		userID = strings.TrimSpace(body.Metadata.UserID)
	}

	req := &provider.ChatRequest{
		Model:       body.Model,
		Messages:    msgs,
		Tools:       tools,
		ToolChoice:  convertAnthropicToolChoice(body.ToolChoice),
		Stream:      body.Stream,
		Temperature: body.Temperature,
		TopP:        body.TopP,
		TopK:        body.TopK,
		MaxTokens:   body.MaxTokens,
		Stop:        body.StopSequences,
		User:        userID,
	}
	return req, userID, nil
}

func extractAnthropicSystem(raw json.RawMessage) string {
	raw = trimJSON(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
		return ""
	}
	if raw[0] == '[' {
		var blocks []anthropicBlockItem
		if err := json.Unmarshal(raw, &blocks); err == nil {
			var parts []string
			for _, b := range blocks {
				if b.Text != "" {
					parts = append(parts, b.Text)
				}
			}
			return strings.Join(parts, "\n")
		}
	}
	return ""
}

func convertAnthropicMessage(m anthropicMsgItem) []provider.ChatMessage {
	raw := trimJSON(m.Content)
	if len(raw) == 0 || string(raw) == "null" {
		return []provider.ChatMessage{{Role: m.Role}}
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return []provider.ChatMessage{{Role: m.Role, Content: s}}
		}
		return nil
	}
	if raw[0] != '[' {
		return []provider.ChatMessage{{Role: m.Role, Content: string(raw)}}
	}

	var blocks []anthropicBlockItem
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return []provider.ChatMessage{{Role: m.Role}}
	}

	var out []provider.ChatMessage
	var textParts []string
	var contentParts []provider.ContentPart
	var toolCalls []provider.ToolCall
	var reasoning strings.Builder

	for _, b := range blocks {
		switch b.Type {
		case "text":
			if b.Text != "" {
				textParts = append(textParts, b.Text)
				contentParts = append(contentParts, provider.ContentPart{Type: "text", Text: b.Text})
			}
		case "image":
			if b.Source != nil {
				imgURL := b.Source.URL
				if imgURL == "" && b.Source.Type == "base64" && b.Source.Data != "" {
					mediaType := b.Source.MediaType
					if mediaType == "" {
						mediaType = "image/png"
					}
					imgURL = "data:" + mediaType + ";base64," + b.Source.Data
				}
				if imgURL != "" {
					contentParts = append(contentParts, provider.ContentPart{
						Type:     "image_url",
						ImageURL: &provider.ImageURL{URL: imgURL},
					})
				}
			}
		case "thinking":
			if b.Thinking != "" {
				if reasoning.Len() > 0 {
					reasoning.WriteString("\n")
				}
				reasoning.WriteString(b.Thinking)
			}
		case "tool_use":
			args := "{}"
			if trimmedArgs := strings.TrimSpace(string(b.Input)); trimmedArgs != "" {
				args = trimmedArgs
			}
			toolCalls = append(toolCalls, provider.ToolCall{
				Index: len(toolCalls),
				ID:    b.ID,
				Type:  "function",
				Function: provider.FunctionCall{
					Name:      b.Name,
					Arguments: args,
				},
			})
		case "tool_result":
			out = append(out, provider.ChatMessage{
				Role:       "tool",
				ToolCallID: b.ToolUseID,
				Content:    extractAnthropicToolResult(b.Content),
			})
		}
	}

	hasMain := len(textParts) > 0 || len(contentParts) > 0 || len(toolCalls) > 0 || len(out) == 0
	if hasMain {
		msg := provider.ChatMessage{
			Role:             m.Role,
			Content:          strings.Join(textParts, "\n"),
			ReasoningContent: reasoning.String(),
			ToolCalls:        toolCalls,
		}
		if hasImagePart(contentParts) {
			msg.Parts = contentParts
		}
		out = append(out, msg)
	}
	return out
}

func hasImagePart(parts []provider.ContentPart) bool {
	for _, p := range parts {
		if p.Type == "image_url" {
			return true
		}
	}
	return false
}

func extractAnthropicToolResult(raw json.RawMessage) string {
	raw = trimJSON(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
	}
	if raw[0] == '[' {
		var blocks []anthropicBlockItem
		if err := json.Unmarshal(raw, &blocks); err == nil {
			var parts []string
			for _, b := range blocks {
				if b.Text != "" {
					parts = append(parts, b.Text)
				}
			}
			return strings.Join(parts, "\n")
		}
	}
	return string(raw)
}

func convertAnthropicToolChoice(raw json.RawMessage) any {
	raw = trimJSON(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var tc struct {
		Type string `json:"type"`
		Name string `json:"name,omitempty"`
	}
	if err := json.Unmarshal(raw, &tc); err != nil {
		return nil
	}
	switch tc.Type {
	case "auto":
		return "auto"
	case "any":
		return "required"
	case "none":
		return "none"
	case "tool":
		if tc.Name != "" {
			return map[string]any{
				"type": "function",
				"function": map[string]any{
					"name": tc.Name,
				},
			}
		}
	}
	return nil
}

func trimJSON(raw json.RawMessage) json.RawMessage {
	return json.RawMessage(strings.TrimSpace(string(raw)))
}

func mapFinishReasonToAnthropicStop(finishReason string) string {
	switch strings.ToLower(strings.TrimSpace(finishReason)) {
	case "tool_calls", "tool_use":
		return "tool_use"
	case "length", "max_tokens":
		return "max_tokens"
	default:
		return "end_turn"
	}
}

func (h *RawHandler) executeAnthropicTranslated(w http.ResponseWriter, r *http.Request, body []byte) {
	preq, reqUser, err := parseAnthropicMessagesRequest(body)
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "invalid_request")
		return
	}

	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
	}
	if reqID == "" {
		reqID = fmt.Sprintf("msg-%d", time.Now().UnixNano())
	}

	pCtx := buildPipelineContext(r, reqID, reqUser)
	if preq.Stream {
		h.streamAnthropicTranslated(r.Context(), w, r, pCtx, preq, reqID)
		return
	}

	resp, err := h.Pipeline.ExecuteChat(r.Context(), pCtx, preq)
	if err != nil {
		normalize.WriteGatewayError(w, r, err)
		return
	}

	writeAnthropicJSONResponse(w, preq.Model, reqID, resp)
}

func writeAnthropicJSONResponse(w http.ResponseWriter, requestedModel, reqID string, resp *provider.ChatResponse) {
	msgID := strings.TrimPrefix(resp.ID, "chatcmpl-")
	if msgID == "" {
		msgID = reqID
	}
	if !strings.HasPrefix(msgID, "msg_") {
		msgID = "msg_" + msgID
	}

	model := resp.Model
	if model == "" {
		model = requestedModel
	}

	contentBlocks := make([]map[string]any, 0, 2)
	stopReason := "end_turn"

	if len(resp.Choices) > 0 {
		ch := resp.Choices[0]
		stopReason = mapFinishReasonToAnthropicStop(ch.FinishReason)
		if ch.Message.ReasoningContent != "" {
			contentBlocks = append(contentBlocks, map[string]any{
				"type":     "thinking",
				"thinking": ch.Message.ReasoningContent,
			})
		}
		if ch.Message.Content != "" {
			contentBlocks = append(contentBlocks, map[string]any{
				"type": "text",
				"text": ch.Message.Content,
			})
		}
		for i, tc := range ch.Message.ToolCalls {
			id := tc.ID
			if id == "" {
				id = fmt.Sprintf("toolu_%s_%d", reqID, i)
			}
			var parsedInput any = map[string]any{}
			if strings.TrimSpace(tc.Function.Arguments) != "" {
				var obj any
				if err := json.Unmarshal([]byte(tc.Function.Arguments), &obj); err == nil {
					parsedInput = obj
				}
			}
			contentBlocks = append(contentBlocks, map[string]any{
				"type":  "tool_use",
				"id":    id,
				"name":  tc.Function.Name,
				"input": parsedInput,
			})
		}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"id":            msgID,
		"type":          "message",
		"role":          "assistant",
		"model":         model,
		"content":       contentBlocks,
		"stop_reason":   stopReason,
		"stop_sequence": nil,
		"usage": map[string]any{
			"input_tokens":  resp.Usage.PromptTokens,
			"output_tokens": resp.Usage.CompletionTokens,
		},
	})
}

func (h *RawHandler) streamAnthropicTranslated(
	ctx context.Context,
	w http.ResponseWriter,
	r *http.Request,
	pCtx *pipeline.PipelineContext,
	preq *provider.ChatRequest,
	reqID string,
) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", "streaming not supported", "stream_unsupported")
		return
	}

	ch, err := h.Pipeline.ExecuteChatStream(ctx, pCtx, preq)
	if err != nil {
		normalize.WriteGatewayError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	writeAnthropicSSE := func(eventName string, payload any) {
		b, _ := json.Marshal(payload)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, b)
		flusher.Flush()
	}

	msgID := "msg_" + strings.ReplaceAll(reqID, "-", "")
	writeAnthropicSSE("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id":            msgID,
			"type":          "message",
			"role":          "assistant",
			"model":         preq.Model,
			"content":       []any{},
			"stop_reason":   nil,
			"stop_sequence": nil,
			"usage": map[string]any{
				"input_tokens":  0,
				"output_tokens": 0,
			},
		},
	})

	type openToolState struct {
		blockIndex int
		id         string
		name       string
	}

	nextIndex := 0
	openKind := "" // "", "thinking", "text", "tool_use"
	openIdx := -1
	activeToolKey := -1
	toolBlocks := make(map[int]*openToolState)

	closeOpenBlock := func() {
		if openKind == "" || openIdx < 0 {
			return
		}
		writeAnthropicSSE("content_block_stop", map[string]any{
			"type":  "content_block_stop",
			"index": openIdx,
		})
		openKind = ""
		openIdx = -1
		activeToolKey = -1
	}

	finalFinishReason := "stop"
	var inTokens, outTokens int

	for ev := range ch {
		if ev.Err != nil {
			writeAnthropicSSE("error", map[string]any{
				"type": "error",
				"error": map[string]any{
					"type":    "api_error",
					"message": ev.Err.Message,
				},
			})
			return
		}

		if ev.FinishReason != "" {
			finalFinishReason = ev.FinishReason
		}
		if ev.Usage != nil {
			if ev.Usage.PromptTokens > 0 {
				inTokens = ev.Usage.PromptTokens
			}
			if ev.Usage.CompletionTokens > 0 {
				outTokens = ev.Usage.CompletionTokens
			}
		}

		if ev.ReasoningContent != "" {
			if openKind != "thinking" {
				closeOpenBlock()
				openKind = "thinking"
				openIdx = nextIndex
				nextIndex++
				writeAnthropicSSE("content_block_start", map[string]any{
					"type":  "content_block_start",
					"index": openIdx,
					"content_block": map[string]any{
						"type":     "thinking",
						"thinking": "",
					},
				})
			}
			writeAnthropicSSE("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": openIdx,
				"delta": map[string]any{
					"type":     "thinking_delta",
					"thinking": ev.ReasoningContent,
				},
			})
		}

		if ev.Content != "" {
			if openKind != "text" {
				closeOpenBlock()
				openKind = "text"
				openIdx = nextIndex
				nextIndex++
				writeAnthropicSSE("content_block_start", map[string]any{
					"type":  "content_block_start",
					"index": openIdx,
					"content_block": map[string]any{
						"type": "text",
						"text": "",
					},
				})
			}
			writeAnthropicSSE("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": openIdx,
				"delta": map[string]any{
					"type": "text_delta",
					"text": ev.Content,
				},
			})
		}

		for _, tc := range ev.ToolCalls {
			st, exists := toolBlocks[tc.Index]
			if !exists {
				closeOpenBlock()
				id := tc.ID
				if id == "" {
					id = fmt.Sprintf("toolu_%s_%d", reqID, tc.Index)
				}
				st = &openToolState{
					blockIndex: nextIndex,
					id:         id,
					name:       tc.Function.Name,
				}
				nextIndex++
				toolBlocks[tc.Index] = st
				openKind = "tool_use"
				openIdx = st.blockIndex
				activeToolKey = tc.Index
				writeAnthropicSSE("content_block_start", map[string]any{
					"type":  "content_block_start",
					"index": st.blockIndex,
					"content_block": map[string]any{
						"type":  "tool_use",
						"id":    st.id,
						"name":  st.name,
						"input": map[string]any{},
					},
				})
			} else if openKind != "tool_use" || activeToolKey != tc.Index {
				// Re-open shouldn't happen on normal streams, keep existing block index targeted.
				if openKind != "tool_use" {
					closeOpenBlock()
				}
			}

			if tc.Function.Arguments != "" {
				writeAnthropicSSE("content_block_delta", map[string]any{
					"type":  "content_block_delta",
					"index": st.blockIndex,
					"delta": map[string]any{
						"type":         "input_json_delta",
						"partial_json": tc.Function.Arguments,
					},
				})
			}
		}
	}

	closeOpenBlock()

	// Ensure stop_reason reflects tool_use when tool calls were streamed cleanly.
	if len(toolBlocks) > 0 && (finalFinishReason == "" || finalFinishReason == "stop") {
		finalFinishReason = "tool_calls"
	}

	writeAnthropicSSE("message_delta", map[string]any{
		"type": "message_delta",
		"delta": map[string]any{
			"stop_reason":   mapFinishReasonToAnthropicStop(finalFinishReason),
			"stop_sequence": nil,
		},
		"usage": map[string]any{
			"input_tokens":  inTokens,
			"output_tokens": outTokens,
		},
	})
	writeAnthropicSSE("message_stop", map[string]any{
		"type": "message_stop",
	})
}
