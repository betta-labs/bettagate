package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/provider"
)

// MediaHandler exposes OpenAI-compatible image and audio endpoints through the
// gateway pipeline (auth, routing, failover, usage events).
type MediaHandler struct {
	Pipeline *pipeline.DataPipeline
}

func mediaPipelineContext(r *http.Request) *pipeline.PipelineContext {
	reqID := r.Header.Get("X-Request-ID")
	orgID := gwMiddleware.OrgIDFromContext(r.Context())
	if orgID == "" {
		orgID = "*"
	}
	var appID, keyID *string
	if v := gwMiddleware.AppIDFromContext(r.Context()); v != "" {
		appID = &v
	}
	if v := gwMiddleware.APIKeyIDFromContext(r.Context()); v != "" {
		keyID = &v
	}
	return &pipeline.PipelineContext{
		OrgID: orgID, AppID: appID, APIKeyID: keyID, RequestID: reqID,
		Metadata: extractRouteMetadata(r),
	}
}

type imageGenerationRequest struct {
	Model          string `json:"model"`
	Prompt         string `json:"prompt"`
	Size           string `json:"size,omitempty"`
	Quality        string `json:"quality,omitempty"`
	N              int    `json:"n,omitempty"`
	ResponseFormat string `json:"response_format,omitempty"`
}

func (h *MediaHandler) ImageGeneration(w http.ResponseWriter, r *http.Request) {
	var body imageGenerationRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if body.Model == "" || body.Prompt == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model and prompt are required", "missing_parameters")
		return
	}
	resp, err := h.Pipeline.ExecuteImageGeneration(r.Context(), mediaPipelineContext(r), &provider.ImageGenerationRequest{
		Model: body.Model, Prompt: body.Prompt, Size: body.Size, Quality: body.Quality,
		N: body.N, ResponseFormat: body.ResponseFormat,
	})
	if err != nil {
		normalize.WriteGatewayError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

type speechRequest struct {
	Model          string   `json:"model"`
	Input          string   `json:"input"`
	Voice          string   `json:"voice"`
	ResponseFormat string   `json:"response_format,omitempty"`
	Speed          *float64 `json:"speed,omitempty"`
}

func (h *MediaHandler) Speech(w http.ResponseWriter, r *http.Request) {
	var body speechRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if body.Model == "" || body.Input == "" || body.Voice == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "model, input and voice are required", "missing_parameters")
		return
	}
	resp, err := h.Pipeline.ExecuteSpeech(r.Context(), mediaPipelineContext(r), &provider.SpeechRequest{
		Model: body.Model, Input: body.Input, Voice: body.Voice,
		ResponseFormat: body.ResponseFormat, Speed: body.Speed,
	})
	if err != nil {
		normalize.WriteGatewayError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", resp.ContentType)
	_, _ = w.Write(resp.Audio)
}

func (h *MediaHandler) Transcription(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid multipart form", "invalid_form")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "file field is required", "missing_file")
		return
	}
	defer file.Close()

	req := &provider.AudioTranscriptionRequest{
		Model:    r.FormValue("model"),
		FileName: header.Filename,
		Language: r.FormValue("language"),
		Prompt:   r.FormValue("prompt"),
	}
	if v := r.FormValue("temperature"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.Temperature = &f
		}
	}
	buf := make([]byte, header.Size)
	if _, err := file.Read(buf); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "failed to read file", "read_failed")
		return
	}
	req.FileBytes = buf

	resp, err := h.Pipeline.ExecuteTranscription(r.Context(), mediaPipelineContext(r), req)
	if err != nil {
		normalize.WriteGatewayError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
