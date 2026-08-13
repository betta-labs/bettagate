package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/provider"
)

func (c *Client) ImageGeneration(ctx context.Context, req *provider.ImageGenerationRequest) (*provider.ImageGenerationResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	payload := map[string]any{"model": model, "prompt": req.Prompt}
	if req.Size != "" {
		payload["size"] = req.Size
	}
	if req.Quality != "" {
		payload["quality"] = req.Quality
	}
	if req.N > 0 {
		payload["n"] = req.N
	}
	if req.ResponseFormat != "" {
		payload["response_format"] = req.ResponseFormat
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("openai: marshal image request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/images/generations", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: build image request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: image request failed: %w", err)
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBytes)
	}

	var out provider.ImageGenerationResponse
	if err := json.Unmarshal(respBytes, &out); err != nil {
		return nil, fmt.Errorf("openai: decode image response: %w", err)
	}
	return &out, nil
}

func (c *Client) Speech(ctx context.Context, req *provider.SpeechRequest) (*provider.SpeechResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	payload := map[string]any{"model": model, "input": req.Input, "voice": req.Voice}
	if req.ResponseFormat != "" {
		payload["response_format"] = req.ResponseFormat
	}
	if req.Speed != nil {
		payload["speed"] = *req.Speed
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("openai: marshal speech request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/audio/speech", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: build speech request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: speech request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, c.transformer.NormalizeError(resp.StatusCode, body)
	}
	audio, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "audio/mpeg"
	}
	return &provider.SpeechResponse{Audio: audio, ContentType: contentType}, nil
}

func (c *Client) Transcription(ctx context.Context, req *provider.AudioTranscriptionRequest) (*provider.AudioTranscriptionResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.WriteField("model", model)
	if req.Language != "" {
		_ = writer.WriteField("language", req.Language)
	}
	if req.Prompt != "" {
		_ = writer.WriteField("prompt", req.Prompt)
	}
	if req.Temperature != nil {
		_ = writer.WriteField("temperature", fmt.Sprintf("%v", *req.Temperature))
	}
	fileName := req.FileName
	if fileName == "" {
		fileName = "audio.mp3"
	}
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(req.FileBytes); err != nil {
		return nil, err
	}
	_ = writer.Close()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/audio/transcriptions", &buf)
	if err != nil {
		return nil, fmt.Errorf("openai: build transcription request: %w", err)
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: transcription request failed: %w", err)
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBytes)
	}

	var out provider.AudioTranscriptionResponse
	if strings.Contains(resp.Header.Get("Content-Type"), "json") {
		if err := json.Unmarshal(respBytes, &out); err != nil {
			return nil, fmt.Errorf("openai: decode transcription response: %w", err)
		}
	} else {
		out.Text = string(respBytes)
	}
	return &out, nil
}

var _ provider.ImageProvider = (*Client)(nil)
var _ provider.AudioProvider = (*Client)(nil)
