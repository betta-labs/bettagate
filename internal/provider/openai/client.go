package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/provider"
)

type Client struct {
	id          string
	name        string
	baseURL     string
	apiKey      string
	rotator     *provider.KeyRotator
	httpClient  *http.Client
	transformer provider.Transformer
}

func NewClient(id, name, baseURL, apiKey string, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	if httpClient == nil {
		httpClient = provider.GetSharedHTTPClient()
	}

	return &Client{
		id:          id,
		name:        name,
		baseURL:     baseURL,
		apiKey:      apiKey,
		rotator:     provider.NewKeyRotator(apiKey),
		httpClient:  httpClient,
		transformer: NewTransformer(),
	}
}

func (c *Client) getAPIKey() string {
	if c.rotator != nil && c.rotator.Count() > 0 {
		return c.rotator.GetKey()
	}
	return c.apiKey
}

func (c *Client) ID() string {
	return c.id
}

func (c *Client) Name() string {
	return c.name
}

func (c *Client) Type() provider.ProviderType {
	return provider.ProviderTypeOpenAI
}

func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:          true,
		Stream:        true,
		Tools:         true,
		Vision:        true,
		JSONMode:      true,
		Reasoning:     true,
		Embeddings:    true,
		Audio:         true,
		Images:        true,
		Transcription: true,
	}
}

// typedClient wraps Client so OpenAI-compatible adapters report their
// registered provider type (mistral, cohere, ollama, ...) instead of "openai",
// keeping routing, audit and UI attribution accurate.
type typedClient struct {
	*Client
	providerType provider.ProviderType
}

func (tc *typedClient) Type() provider.ProviderType {
	return tc.providerType
}

func (tc *typedClient) Capabilities() provider.Capabilities {
	// Inherit base OpenAI capabilities
	return tc.Client.Capabilities()
}

func NewTypedClient(id, name, baseURL, apiKey string, typ provider.ProviderType, httpClient *http.Client) provider.Provider {
	base := NewClient(id, name, baseURL, apiKey, httpClient)
	return &typedClient{
		Client:       base,
		providerType: typ,
	}
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	bodyBytes, err := c.transformer.TransformRequest(req)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to build request payload: %w", err)
	}

	url := c.baseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: failed to create http request: %w", err)
	}

	c.transformer.SetupHeaders(httpReq, c.getAPIKey())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: outbound request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBody)
	}

	return c.transformer.TransformResponse(respBody, resp.StatusCode)
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	req.Stream = true
	bodyBytes, err := c.transformer.TransformRequest(req)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to build stream request payload: %w", err)
	}

	url := c.baseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: failed to create stream http request: %w", err)
	}

	c.transformer.SetupHeaders(httpReq, c.getAPIKey())
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: outbound stream request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBody)
	}

	eventChan := make(chan provider.StreamEvent, 100)

	go func() {
		defer resp.Body.Close()
		defer close(eventChan)

		reader := bufio.NewReader(resp.Body)

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			line, err := reader.ReadBytes('\n')
			if err != nil {
				if err != io.EOF {
					gwErr := c.transformer.NormalizeError(http.StatusInternalServerError, []byte(err.Error()))
					eventChan <- provider.StreamEvent{Err: gwErr}
				}
				return
			}

			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}

			if event, err := c.transformer.TransformStreamChunk(line); err != nil {
				gwErr := c.transformer.NormalizeError(http.StatusInternalServerError, []byte(err.Error()))
				select {
				case eventChan <- provider.StreamEvent{Err: gwErr}:
				case <-ctx.Done():
				}
				return
			} else if event != nil {
				select {
				case eventChan <- *event:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return eventChan, nil
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	payload := map[string]any{
		"model": model,
		"input": req.Input,
	}
	if req.EncodingFormat != "" {
		payload["encoding_format"] = req.EncodingFormat
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to marshal embedding payload: %w", err)
	}

	url := c.baseURL + "/embeddings"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: failed to create embedding http request: %w", err)
	}

	c.transformer.SetupHeaders(httpReq, c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: outbound embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to read embedding response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBody)
	}

	var embResp provider.EmbeddingResponse
	if err := json.Unmarshal(respBody, &embResp); err != nil {
		return nil, fmt.Errorf("openai: failed to unmarshal embedding response: %w", err)
	}
	return &embResp, nil
}

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	payload := map[string]any{
		"model":     model,
		"query":     req.Query,
		"documents": req.Documents,
	}
	if req.TopN > 0 {
		payload["top_n"] = req.TopN
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to marshal rerank payload: %w", err)
	}

	// Default to /rerank for OpenAI-compatible providers that support it (e.g. Jina, Cohere compatible)
	url := c.baseURL + "/rerank"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: failed to create rerank http request: %w", err)
	}

	c.transformer.SetupHeaders(httpReq, c.getAPIKey())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: outbound rerank request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to read rerank response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBody)
	}

	var rerankResp provider.RerankResponse
	if err := json.Unmarshal(respBody, &rerankResp); err != nil {
		// Some providers might return a different structure, but we expect the one defined in provider.go
		return nil, fmt.Errorf("openai: failed to unmarshal rerank response: %w", err)
	}
	return &rerankResp, nil
}

// ListModels queries the upstream /models endpoint for live model discovery.
func (c *Client) ListModels(ctx context.Context) ([]provider.DiscoveredModel, error) {
	url := c.baseURL + "/models"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to create list-models request: %w", err)
	}

	c.transformer.SetupHeaders(httpReq, c.getAPIKey())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: outbound list-models request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai: failed to read list-models response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, c.transformer.NormalizeError(resp.StatusCode, respBody)
	}

	var parsed struct {
		Data []provider.DiscoveredModel `json:"data"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("openai: failed to parse list-models response: %w", err)
	}
	return parsed.Data, nil
}
