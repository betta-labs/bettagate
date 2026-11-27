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

type openAIResponsesBody struct {
	Model           string              `json:"model"`
	Instructions    string              `json:"instructions,omitempty"`
	Input           json.RawMessage     `json:"input"`
	Tools           []responsesToolItem `json:"tools,omitempty"`
	ToolChoice      json.RawMessage     `json:"tool_choice,omitempty"`
	MaxOutputTokens *int                `json:"max_output_tokens,omitempty"`
	Temperature     *float64            `json:"temperature,omitempty"`
	TopP            *float64            `json:"top_p,omitempty"`
	Stream          bool                `json:"stream,omitempty"`
	User            string              `json:"user,omitempty"`
	Metadata        map[string]string   `json:"metadata,omitempty"`
}

type responsesInputItem struct {
	Type      string          `json:"type,omitempty"`
	Role      string          `json:"role,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	ID        string          `json:"id,omitempty"`
	CallID    string          `json:"call_id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments string          `json:"arguments,omitempty"`
	Output    json.RawMessage `json:"output,omitempty"`
}

type responsesContentPart struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
}

type responsesToolItem struct {
	Type        string                       `json:"type"`
	Name        string                       `json:"name,omitempty"`
	Description string                       `json:"description,omitempty"`
	Parameters  map[string]any               `json:"parameters,omitempty"`
	Function    *provider.FunctionDefinition `json:"function,omitempty"`
}

// parseOpenAIResponsesRequest translates an OpenAI /v1/responses request body
// into BettaGate's unified provider.ChatRequest so Codex CLI and Responses SDK
// clients can target any chat-capable upstream (DeepSeek, Qwen, Anthropic, etc.).
func parseOpenAIResponsesRequest(raw []byte) (*provider.ChatRequest, string, error) {
	var body openAIResponsesBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", fmt.Errorf("invalid JSON body: %w", err)
	}
	if strings.TrimSpace(body.Model) == "" {
		return nil, "", fmt.Errorf("model is required")
	}

	var msgs []provider.ChatMessage
	if strings.TrimSpace(body.Instructions) != "" {
		msgs = append(msgs, provider.ChatMessage{
			Role:    "system",
			Content: body.Instructions,
		})
	}

	convertedInput, err := convertResponsesInput(body.Input)
	if err != nil {
		return nil, "", err
	}
	msgs = append(msgs, convertedInput...)

	var tools []provider.Tool
	for _, t := range body.Tools {
		if t.Function != nil && t.Function.Name != "" {
			tools = append(tools, provider.Tool{
				Type:     "function",
				Function: *t.Function,
			})
			continue
		}
		if t.Type == "function" && t.Name != "" {
			tools = append(tools, provider.Tool{
				Type: "function",
				Function: provider.FunctionDefinition{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.Parameters,
				},
			})
		}
	}

	userID := strings.TrimSpace(body.User)
	if userID == "" && body.Metadata != nil {
		userID = strings.TrimSpace(body.Metadata["user_id"])
	}

	return &provider.ChatRequest{
		Model:       body.Model,
		Messages:    msgs,
		Tools:       tools,
		ToolChoice:  convertResponsesToolChoice(body.ToolChoice),
		Stream:      body.Stream,
		Temperature: body.Temperature,
		TopP:        body.TopP,
		MaxTokens:   body.MaxOutputTokens,
		User:        userID,
	}, userID, nil
}

func convertResponsesInput(raw json.RawMessage) ([]provider.ChatMessage, error) {
	raw = trimJSON(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("input is required")
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("invalid input string: %w", err)
		}
		return []provider.ChatMessage{{Role: "user", Content: s}}, nil
	}
	if raw[0] != '[' {
		return nil, fmt.Errorf("input must be a string or array")
	}

	var items []responsesInputItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("invalid input array: %w", err)
	}

	var msgs []provider.ChatMessage
	for _, item := range items {
		switch item.Type {
		case "function_call":
			callID := item.CallID
			if callID == "" {
				callID = item.ID
			}
			tc := provider.ToolCall{
				ID:   callID,
				Type: "function",
				Function: provider.FunctionCall{
					Name:      item.Name,
					Arguments: item.Arguments,
				},
			}
			// Merge consecutive assistant tool calls into a single assistant turn.
			if len(msgs) > 0 && msgs[len(msgs)-1].Role == "assistant" {
				tc.Index = len(msgs[len(msgs)-1].ToolCalls)
				msgs[len(msgs)-1].ToolCalls = append(msgs[len(msgs)-1].ToolCalls, tc)
			} else {
				msgs = append(msgs, provider.ChatMessage{
					Role:      "assistant",
					ToolCalls: []provider.ToolCall{tc},
				})
			}
		case "function_call_output":
			callID := item.CallID
			if callID == "" {
				callID = item.ID
			}
			msgs = append(msgs, provider.ChatMessage{
				Role:       "tool",
				ToolCallID: callID,
				Content:    extractResponsesScalarText(item.Output),
			})
		case "reasoning":
			// Reasoning summaries in prior turns do not need separate user turns.
			continue
		default:
			role := strings.ToLower(strings.TrimSpace(item.Role))
			if role == "" {
				role = "user"
			}
			if role == "developer" {
				role = "system"
			}
			text, parts := extractResponsesMessageContent(item.Content)
			msg := provider.ChatMessage{
				Role:    role,
				Content: text,
			}
			if hasImagePart(parts) {
				msg.Parts = parts
			}
			msgs = append(msgs, msg)
		}
	}
	return msgs, nil
}

func extractResponsesMessageContent(raw json.RawMessage) (string, []provider.ContentPart) {
	raw = trimJSON(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s, nil
		}
		return "", nil
	}
	if raw[0] == '[' {
		var rParts []responsesContentPart
		if err := json.Unmarshal(raw, &rParts); err == nil {
			var texts []string
			var parts []provider.ContentPart
			for _, p := range rParts {
				switch p.Type {
				case "input_text", "output_text", "text":
					if p.Text != "" {
						texts = append(texts, p.Text)
						parts = append(parts, provider.ContentPart{Type: "text", Text: p.Text})
					}
				case "input_image", "image_url":
					if p.ImageURL != "" {
						parts = append(parts, provider.ContentPart{
							Type:     "image_url",
							ImageURL: &provider.ImageURL{URL: p.ImageURL},
						})
					}
				}
			}
			return strings.Join(texts, "\n"), parts
		}
	}
	return string(raw), nil
}

func extractResponsesScalarText(raw json.RawMessage) string {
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
	text, _ := extractResponsesMessageContent(raw)
	return text
}

func convertResponsesToolChoice(raw json.RawMessage) any {
	raw = trimJSON(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var mode string
		if err := json.Unmarshal(raw, &mode); err == nil {
			return mode
		}
		return nil
	}
	var obj struct {
		Type     string `json:"type"`
		Name     string `json:"name,omitempty"`
		Function *struct {
			Name string `json:"name"`
		} `json:"function,omitempty"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil
	}
	name := obj.Name
	if name == "" && obj.Function != nil {
		name = obj.Function.Name
	}
	if obj.Type == "function" && name != "" {
		return map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": name,
			},
		}
	}
	return nil
}

func (h *RawHandler) executeResponsesTranslated(w http.ResponseWriter, r *http.Request, body []byte) {
	preq, reqUser, err := parseOpenAIResponsesRequest(body)
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "invalid_request")
		return
	}

	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = chiMiddleware.GetReqID(r.Context())
	}
	if reqID == "" {
		reqID = fmt.Sprintf("resp-%d", time.Now().UnixNano())
	}

	pCtx := buildPipelineContext(r, reqID, reqUser)
	if preq.Stream {
		h.streamResponsesTranslated(r.Context(), w, r, pCtx, preq, reqID)
		return
	}

	resp, err := h.Pipeline.ExecuteChat(r.Context(), pCtx, preq)
	if err != nil {
		normalize.WriteGatewayError(w, r, err)
		return
	}

	writeResponsesJSONResponse(w, preq.Model, reqID, resp)
}

func writeResponsesJSONResponse(w http.ResponseWriter, requestedModel, reqID string, resp *provider.ChatResponse) {
	respID := strings.TrimPrefix(resp.ID, "chatcmpl-")
	if respID == "" {
		respID = reqID
	}
	if !strings.HasPrefix(respID, "resp_") {
		respID = "resp_" + respID
	}
	model := resp.Model
	if model == "" {
		model = requestedModel
	}

	output := make([]map[string]any, 0, 2)
	var outputText string
	if len(resp.Choices) > 0 {
		ch := resp.Choices[0]
		if ch.Message.ReasoningContent != "" {
			output = append(output, map[string]any{
				"id":     "rs_" + reqID,
				"type":   "reasoning",
				"status": "completed",
				"summary": []map[string]any{
					{"type": "summary_text", "text": ch.Message.ReasoningContent},
				},
			})
		}
		if ch.Message.Content != "" || len(ch.Message.ToolCalls) == 0 {
			outputText = ch.Message.Content
			output = append(output, map[string]any{
				"id":     "msg_" + reqID,
				"type":   "message",
				"role":   "assistant",
				"status": "completed",
				"content": []map[string]any{
					{
						"type":        "output_text",
						"text":        ch.Message.Content,
						"annotations": []any{},
					},
				},
			})
		}
		for i, tc := range ch.Message.ToolCalls {
			callID := tc.ID
			if callID == "" {
				callID = fmt.Sprintf("call_%s_%d", reqID, i)
			}
			output = append(output, map[string]any{
				"id":        fmt.Sprintf("fc_%s_%d", reqID, i),
				"type":      "function_call",
				"call_id":   callID,
				"name":      tc.Function.Name,
				"arguments": tc.Function.Arguments,
				"status":    "completed",
			})
		}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"id":          respID,
		"object":      "response",
		"created_at":  time.Now().Unix(),
		"status":      "completed",
		"model":       model,
		"output":      output,
		"output_text": outputText,
		"usage": map[string]any{
			"input_tokens":  resp.Usage.PromptTokens,
			"output_tokens": resp.Usage.CompletionTokens,
			"total_tokens":  resp.Usage.TotalTokens,
		},
	})
}

func (h *RawHandler) streamResponsesTranslated(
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

	writeRespSSE := func(eventName string, payload any) {
		b, _ := json.Marshal(payload)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, b)
		flusher.Flush()
	}

	respID := "resp_" + strings.ReplaceAll(reqID, "-", "")
	createdAt := time.Now().Unix()

	baseEnvelope := func(status string, output []any, usageObj map[string]any) map[string]any {
		env := map[string]any{
			"id":         respID,
			"object":     "response",
			"created_at": createdAt,
			"status":     status,
			"model":      preq.Model,
			"output":     output,
		}
		if usageObj != nil {
			env["usage"] = usageObj
		}
		return env
	}

	writeRespSSE("response.created", map[string]any{
		"type":     "response.created",
		"response": baseEnvelope("in_progress", []any{}, nil),
	})
	writeRespSSE("response.in_progress", map[string]any{
		"type":     "response.in_progress",
		"response": baseEnvelope("in_progress", []any{}, nil),
	})

	var completedOutput []any
	outputIndex := 0

	reasoningStarted := false
	reasoningDone := false
	reasoningID := "rs_" + reqID
	var reasoningBuf strings.Builder

	msgStarted := false
	msgDone := false
	msgID := "msg_" + reqID
	msgOutputIndex := -1
	var textBuf strings.Builder

	type respToolState struct {
		outputIndex int
		itemID      string
		callID      string
		name        string
		args        strings.Builder
		closed      bool
	}
	toolStates := make(map[int]*respToolState)
	var toolOrder []int

	closeReasoning := func() {
		if !reasoningStarted || reasoningDone {
			return
		}
		reasoningDone = true
		writeRespSSE("response.reasoning_summary_text.done", map[string]any{
			"type":          "response.reasoning_summary_text.done",
			"item_id":       reasoningID,
			"output_index":  outputIndex - 1,
			"summary_index": 0,
			"text":          reasoningBuf.String(),
		})
		item := map[string]any{
			"id":     reasoningID,
			"type":   "reasoning",
			"status": "completed",
			"summary": []map[string]any{
				{"type": "summary_text", "text": reasoningBuf.String()},
			},
		}
		writeRespSSE("response.output_item.done", map[string]any{
			"type":         "response.output_item.done",
			"output_index": outputIndex - 1,
			"item":         item,
		})
		completedOutput = append(completedOutput, item)
	}

	closeMessage := func() {
		if !msgStarted || msgDone {
			return
		}
		msgDone = true
		fullText := textBuf.String()
		writeRespSSE("response.output_text.done", map[string]any{
			"type":          "response.output_text.done",
			"item_id":       msgID,
			"output_index":  msgOutputIndex,
			"content_index": 0,
			"text":          fullText,
		})
		part := map[string]any{
			"type":        "output_text",
			"text":        fullText,
			"annotations": []any{},
		}
		writeRespSSE("response.content_part.done", map[string]any{
			"type":          "response.content_part.done",
			"item_id":       msgID,
			"output_index":  msgOutputIndex,
			"content_index": 0,
			"part":          part,
		})
		item := map[string]any{
			"id":      msgID,
			"type":    "message",
			"role":    "assistant",
			"status":  "completed",
			"content": []any{part},
		}
		writeRespSSE("response.output_item.done", map[string]any{
			"type":         "response.output_item.done",
			"output_index": msgOutputIndex,
			"item":         item,
		})
		completedOutput = append(completedOutput, item)
	}

	var inTokens, outTokens, totalTokens int

	for ev := range ch {
		if ev.Err != nil {
			writeRespSSE("error", map[string]any{
				"type":    "error",
				"message": ev.Err.Message,
			})
			return
		}
		if ev.Usage != nil {
			inTokens = ev.Usage.PromptTokens
			outTokens = ev.Usage.CompletionTokens
			totalTokens = ev.Usage.TotalTokens
		}

		if ev.ReasoningContent != "" {
			if !reasoningStarted {
				reasoningStarted = true
				idx := outputIndex
				outputIndex++
				writeRespSSE("response.output_item.added", map[string]any{
					"type":         "response.output_item.added",
					"output_index": idx,
					"item": map[string]any{
						"id":      reasoningID,
						"type":    "reasoning",
						"status":  "in_progress",
						"summary": []any{},
					},
				})
			}
			reasoningBuf.WriteString(ev.ReasoningContent)
			writeRespSSE("response.reasoning_summary_text.delta", map[string]any{
				"type":          "response.reasoning_summary_text.delta",
				"item_id":       reasoningID,
				"output_index":  outputIndex - 1,
				"summary_index": 0,
				"delta":         ev.ReasoningContent,
			})
		}

		if ev.Content != "" {
			closeReasoning()
			if !msgStarted {
				msgStarted = true
				msgOutputIndex = outputIndex
				outputIndex++
				writeRespSSE("response.output_item.added", map[string]any{
					"type":         "response.output_item.added",
					"output_index": msgOutputIndex,
					"item": map[string]any{
						"id":      msgID,
						"type":    "message",
						"role":    "assistant",
						"status":  "in_progress",
						"content": []any{},
					},
				})
				writeRespSSE("response.content_part.added", map[string]any{
					"type":          "response.content_part.added",
					"item_id":       msgID,
					"output_index":  msgOutputIndex,
					"content_index": 0,
					"part": map[string]any{
						"type":        "output_text",
						"text":        "",
						"annotations": []any{},
					},
				})
			}
			textBuf.WriteString(ev.Content)
			writeRespSSE("response.output_text.delta", map[string]any{
				"type":          "response.output_text.delta",
				"item_id":       msgID,
				"output_index":  msgOutputIndex,
				"content_index": 0,
				"delta":         ev.Content,
			})
		}

		for _, tc := range ev.ToolCalls {
			closeReasoning()
			closeMessage()
			st, exists := toolStates[tc.Index]
			if !exists {
				callID := tc.ID
				if callID == "" {
					callID = fmt.Sprintf("call_%s_%d", reqID, tc.Index)
				}
				st = &respToolState{
					outputIndex: outputIndex,
					itemID:      fmt.Sprintf("fc_%s_%d", reqID, tc.Index),
					callID:      callID,
					name:        tc.Function.Name,
				}
				outputIndex++
				toolStates[tc.Index] = st
				toolOrder = append(toolOrder, tc.Index)
				writeRespSSE("response.output_item.added", map[string]any{
					"type":         "response.output_item.added",
					"output_index": st.outputIndex,
					"item": map[string]any{
						"id":        st.itemID,
						"type":      "function_call",
						"call_id":   st.callID,
						"name":      st.name,
						"arguments": "",
						"status":    "in_progress",
					},
				})
			}
			if tc.Function.Arguments != "" {
				st.args.WriteString(tc.Function.Arguments)
				writeRespSSE("response.function_call_arguments.delta", map[string]any{
					"type":         "response.function_call_arguments.delta",
					"item_id":      st.itemID,
					"output_index": st.outputIndex,
					"delta":        tc.Function.Arguments,
				})
			}
		}
	}

	closeReasoning()
	closeMessage()

	for _, idx := range toolOrder {
		st := toolStates[idx]
		if st == nil || st.closed {
			continue
		}
		st.closed = true
		fullArgs := st.args.String()
		writeRespSSE("response.function_call_arguments.done", map[string]any{
			"type":         "response.function_call_arguments.done",
			"item_id":      st.itemID,
			"output_index": st.outputIndex,
			"arguments":    fullArgs,
		})
		item := map[string]any{
			"id":        st.itemID,
			"type":      "function_call",
			"call_id":   st.callID,
			"name":      st.name,
			"arguments": fullArgs,
			"status":    "completed",
		}
		writeRespSSE("response.output_item.done", map[string]any{
			"type":         "response.output_item.done",
			"output_index": st.outputIndex,
			"item":         item,
		})
		completedOutput = append(completedOutput, item)
	}

	if totalTokens == 0 && (inTokens > 0 || outTokens > 0) {
		totalTokens = inTokens + outTokens
	}
	usageObj := map[string]any{
		"input_tokens":  inTokens,
		"output_tokens": outTokens,
		"total_tokens":  totalTokens,
	}
	writeRespSSE("response.completed", map[string]any{
		"type":     "response.completed",
		"response": baseEnvelope("completed", completedOutput, usageObj),
	})
}
