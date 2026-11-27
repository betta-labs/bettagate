package gemini

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

const defaultBaseURL = "https://generativelanguage.googleapis.com"

type Client struct {
	id         string
	name       string
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewClient(id, name, baseURL, apiKey string, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = provider.GetSharedHTTPClient()
	}
	return &Client{
		id:         id,
		name:       name,
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeGemini }

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:       true,
		Stream:     true,
		Tools:      true,
		Vision:     true,
		JSONMode:   true,
		Embeddings: true,
		Rerank:     false,
	}
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("gemini: rerank not supported")
}

// --- Gemini request/response types ---

type geminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiFunctionCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type geminiFunctionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type geminiPart struct {
	Text             string                  `json:"text,omitempty"`
	InlineData       *geminiInlineData       `json:"inlineData,omitempty"`
	FunctionCall     *geminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

type geminiFunctionDeclaration struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type geminiTool struct {
	FunctionDeclarations []geminiFunctionDeclaration `json:"functionDeclarations"`
}

type geminiRequest struct {
	Contents          []geminiContent   `json:"contents"`
	SystemInstruction *geminiContent    `json:"systemInstruction,omitempty"`
	Tools             []geminiTool      `json:"tools,omitempty"`
	GenerationConfig  *generationConfig `json:"generationConfig,omitempty"`
}

type generationConfig struct {
	Temperature      *float64 `json:"temperature,omitempty"`
	MaxOutTokens     *int     `json:"maxOutputTokens,omitempty"`
	ResponseMimeType string   `json:"responseMimeType,omitempty"`
}

type geminiCandidate struct {
	Content      geminiContent `json:"content"`
	FinishReason string        `json:"finishReason"`
}

type geminiUsage struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

type geminiResponse struct {
	Candidates    []geminiCandidate `json:"candidates"`
	UsageMetadata geminiUsage       `json:"usageMetadata"`
	Error         *geminiError      `json:"error,omitempty"`
}

type geminiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// transformRequest converts a provider.ChatRequest to the Gemini generateContent format.
func transformRequest(req *provider.ChatRequest) geminiRequest {
	var contents []geminiContent
	var systemInst *geminiContent

	for _, m := range req.Messages {
		role := m.Role
		if role == "assistant" {
			role = "model"
		} else if role == "tool" {
			role = "user"
		}

		var parts []geminiPart

		// Process Vision Parts if available
		if len(m.Parts) > 0 {
			for _, p := range m.Parts {
				if p.Type == "text" && p.Text != "" {
					parts = append(parts, geminiPart{Text: p.Text})
				} else if p.Type == "image_url" && p.ImageURL != nil {
					url := p.ImageURL.URL
					if strings.HasPrefix(url, "data:") {
						idx := strings.Index(url, ";base64,")
						if idx > 0 {
							mimeType := strings.TrimPrefix(url[:idx], "data:")
							base64Data := url[idx+8:]
							parts = append(parts, geminiPart{
								InlineData: &geminiInlineData{
									MimeType: mimeType,
									Data:     base64Data,
								},
							})
						}
					}
				}
			}
		}

		// Multi-turn tool use: assistant functionCall parts and tool-result
		// functionResponse parts round-trip through the gateway intact.
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			for _, tc := range m.ToolCalls {
				var args map[string]any
				if tc.Function.Arguments != "" {
					_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
				}
				if args == nil {
					args = map[string]any{}
				}
				parts = append(parts, geminiPart{
					FunctionCall: &geminiFunctionCall{Name: tc.Function.Name, Args: args},
				})
			}
		}

		if m.Role == "tool" {
			parts = append(parts, geminiPart{
				FunctionResponse: &geminiFunctionResponse{
					Name:     m.Name,
					Response: map[string]any{"result": m.Content},
				},
			})
		}

		if len(parts) == 0 && m.Content != "" {
			parts = append(parts, geminiPart{Text: m.Content})
		}

		if m.Role == "system" {
			systemInst = &geminiContent{
				Role:  "system",
				Parts: parts,
			}
			continue
		}

		contents = append(contents, geminiContent{
			Role:  role,
			Parts: parts,
		})
	}

	genCfg := &generationConfig{
		Temperature:  req.Temperature,
		MaxOutTokens: req.MaxTokens,
	}

	if req.ResponseFormat != nil && req.ResponseFormat.Type == "json_object" {
		genCfg.ResponseMimeType = "application/json"
	}

	var gemTools []geminiTool
	if len(req.Tools) > 0 {
		var decls []geminiFunctionDeclaration
		for _, t := range req.Tools {
			if t.Type == "function" {
				decls = append(decls, geminiFunctionDeclaration{
					Name:        t.Function.Name,
					Description: t.Function.Description,
					Parameters:  t.Function.Parameters,
				})
			}
		}
		if len(decls) > 0 {
			gemTools = append(gemTools, geminiTool{FunctionDeclarations: decls})
		}
	}

	return geminiRequest{
		Contents:          contents,
		SystemInstruction: systemInst,
		Tools:             gemTools,
		GenerationConfig:  genCfg,
	}
}

func (c *Client) upstreamModel(req *provider.ChatRequest) string {
	if req.UpstreamModel != "" {
		return req.UpstreamModel
	}
	return req.Model
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	model := c.upstreamModel(req)
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", c.baseURL, model, c.apiKey)

	gemReq := transformRequest(req)
	payload, err := json.Marshal(gemReq)
	if err != nil {
		return nil, fmt.Errorf("gemini: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("gemini: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini: http call failed: %w", err)
	}
	defer resp.Body.Close()

	var gemResp geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&gemResp); err != nil {
		return nil, fmt.Errorf("gemini: decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK || gemResp.Error != nil {
		msg := "gemini upstream error"
		if gemResp.Error != nil {
			msg = gemResp.Error.Message
		}
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "upstream_error", msg, nil)
	}

	text := ""
	var toolCalls []provider.ToolCall

	if len(gemResp.Candidates) > 0 {
		for _, part := range gemResp.Candidates[0].Content.Parts {
			if part.Text != "" {
				text += part.Text
			}
			if part.FunctionCall != nil {
				argsBytes, _ := json.Marshal(part.FunctionCall.Args)
				toolCalls = append(toolCalls, provider.ToolCall{
					ID:   fmt.Sprintf("call_%s", part.FunctionCall.Name),
					Type: "function",
					Function: provider.FunctionCall{
						Name:      part.FunctionCall.Name,
						Arguments: string(argsBytes),
					},
				})
			}
		}
	}

	finishReason := "stop"
	if len(gemResp.Candidates) > 0 && gemResp.Candidates[0].FinishReason != "" {
		finishReason = strings.ToLower(gemResp.Candidates[0].FinishReason)
	}

	return &provider.ChatResponse{
		ID:    fmt.Sprintf("chatcmpl-%s", model),
		Model: model,
		Choices: []provider.Choice{
			{
				Index: 0,
				Message: provider.ChatMessage{
					Role:      "assistant",
					Content:   text,
					ToolCalls: toolCalls,
				},
				FinishReason: finishReason,
			},
		},
		Usage: provider.Usage{
			PromptTokens:     gemResp.UsageMetadata.PromptTokenCount,
			CompletionTokens: gemResp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      gemResp.UsageMetadata.TotalTokenCount,
		},
	}, nil
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	model := c.upstreamModel(req)
	url := fmt.Sprintf("%s/v1beta/models/%s:streamGenerateContent?key=%s&alt=sse",
		c.baseURL, model, c.apiKey)

	gemReq := transformRequest(req)
	payload, err := json.Marshal(gemReq)
	if err != nil {
		return nil, fmt.Errorf("gemini: marshal stream request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("gemini: build stream request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini: stream request failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "upstream_error",
			fmt.Sprintf("gemini stream returned status %d", resp.StatusCode), nil)
	}

	ch := make(chan provider.StreamEvent, 64)

	go func() {
		defer close(ch)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}

			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" || data == "[DONE]" {
				continue
			}

			var chunk geminiResponse
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}

			text := ""
			var toolCalls []provider.ToolCall
			if len(chunk.Candidates) > 0 {
				for _, p := range chunk.Candidates[0].Content.Parts {
					if p.Text != "" {
						text += p.Text
					}
					if p.FunctionCall != nil {
						argsBytes, _ := json.Marshal(p.FunctionCall.Args)
						toolCalls = append(toolCalls, provider.ToolCall{
							ID:   fmt.Sprintf("call_%s", p.FunctionCall.Name),
							Type: "function",
							Function: provider.FunctionCall{
								Name:      p.FunctionCall.Name,
								Arguments: string(argsBytes),
							},
						})
					}
				}
			}

			ev := provider.StreamEvent{
				Content:   text,
				ToolCalls: toolCalls,
			}

			if chunk.UsageMetadata.TotalTokenCount > 0 {
				ev.Usage = &provider.Usage{
					PromptTokens:     chunk.UsageMetadata.PromptTokenCount,
					CompletionTokens: chunk.UsageMetadata.CandidatesTokenCount,
					TotalTokens:      chunk.UsageMetadata.TotalTokenCount,
				}
			}

			select {
			case ch <- ev:
			case <-ctx.Done():
				return
			}
		}

		if err := scanner.Err(); err != nil {
			gwErr := normalize.NewGatewayError(http.StatusBadGateway, "api_error", "stream_read_error",
				"error reading gemini stream", err)
			select {
			case ch <- provider.StreamEvent{Err: gwErr}:
			default:
			}
		}
	}()

	return ch, nil
}

// Compile-time interface check
var _ provider.Provider = (*Client)(nil)

type geminiEmbedRequest struct {
	Content struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"content"`
}

type geminiEmbedResponse struct {
	Embedding struct {
		Values []float64 `json:"values"`
	} `json:"embedding"`
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	if model == "" {
		model = "text-embedding-004"
	}

	url := fmt.Sprintf("%s/v1beta/models/%s:embedContent?key=%s", c.baseURL, model, c.apiKey)

	dataItems := make([]provider.EmbeddingData, 0, len(req.Input))
	totalTokens := 0

	for idx, text := range req.Input {
		var body geminiEmbedRequest
		body.Content.Parts = []struct {
			Text string `json:"text"`
		}{{Text: text}}

		bodyBytes, _ := json.Marshal(body)
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, fmt.Errorf("gemini: failed to create embed request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("gemini: embed request failed: %w", err)
		}

		respBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "gemini_embed_failed", string(respBytes), nil)
		}

		var gemResp geminiEmbedResponse
		if err := json.Unmarshal(respBytes, &gemResp); err != nil {
			return nil, fmt.Errorf("gemini: failed to unmarshal embed response: %w", err)
		}

		dataItems = append(dataItems, provider.EmbeddingData{
			Object:    "embedding",
			Embedding: gemResp.Embedding.Values,
			Index:     idx,
		})
		totalTokens += len(text) / 4
	}

	return &provider.EmbeddingResponse{
		Object: "list",
		Data:   dataItems,
		Model:  model,
		Usage: provider.Usage{
			PromptTokens: totalTokens,
			TotalTokens:  totalTokens,
		},
	}, nil
}

// ListModels queries Google Gemini's GET /v1beta/models endpoint for live models.
func (c *Client) ListModels(ctx context.Context) ([]provider.DiscoveredModel, error) {
	url := fmt.Sprintf("%s/v1beta/models?key=%s", c.baseURL, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("gemini: create list-models request failed: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini: list-models failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gemini: read list-models response failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "gemini_list_models_failed", string(body), nil)
	}

	var parsed struct {
		Models []struct {
			Name             string   `json:"name"`
			DisplayName      string   `json:"displayName"`
			InputTokenLimit  int      `json:"inputTokenLimit"`
			SupportedMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("gemini: parse list-models response failed: %w", err)
	}
	out := make([]provider.DiscoveredModel, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		id := strings.TrimPrefix(m.Name, "models/")
		if id == "" {
			continue
		}
		out = append(out, provider.DiscoveredModel{
			ID:            id,
			DisplayName:   m.DisplayName,
			OwnedBy:       "google",
			ContextWindow: m.InputTokenLimit,
		})
	}
	return out, nil
}
