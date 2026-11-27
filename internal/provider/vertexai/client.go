package vertexai

import (
	"bufio"
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

const cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

// Client is a native Google Vertex AI (Gemini) adapter using service-account
// OAuth2 JWT bearer tokens against the AI Platform endpoints.
type Client struct {
	id          string
	name        string
	baseURL     string
	region      string
	project     string
	clientEmail string
	tokenURI    string
	privateKey  *rsa.PrivateKey
	httpClient  *http.Client

	tokenMu     sync.Mutex
	accessToken string
	tokenExpiry time.Time
}

type serviceAccount struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

func NewClient(id, name, regionOrBase, apiKey string) *Client {
	baseURL := ""
	region := regionOrBase
	if strings.HasPrefix(regionOrBase, "http://") || strings.HasPrefix(regionOrBase, "https://") {
		baseURL = strings.TrimSuffix(regionOrBase, "/")
		region = "us-central1"
	}
	if region == "" {
		region = "us-central1"
	}
	if baseURL == "" {
		baseURL = "https://" + region + "-aiplatform.googleapis.com"
	}

	var sa serviceAccount
	_ = json.Unmarshal([]byte(apiKey), &sa)
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	var key *rsa.PrivateKey
	if block, _ := pem.Decode([]byte(sa.PrivateKey)); block != nil {
		if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
			if rsaKey, ok := parsed.(*rsa.PrivateKey); ok {
				key = rsaKey
			}
		}
	}
	return &Client{
		id:          id,
		name:        name,
		baseURL:     baseURL,
		region:      region,
		project:     sa.ProjectID,
		clientEmail: sa.ClientEmail,
		tokenURI:    sa.TokenURI,
		privateKey:  key,
		httpClient:  provider.NewHTTPClient(120 * time.Second),
	}
}

// NewClientWithConfig builds a Vertex AI client from structured config. The
// region is taken from metadata["region"] when present, falling back to the
// legacy convention where base_url carries the region (or a full endpoint).
// The credential must be a valid service-account JSON; misconfiguration fails
// fast here instead of on the first request.
func NewClientWithConfig(cfg provider.Config, httpClient *http.Client) (*Client, error) {
	baseURL := ""
	region := cfg.MetadataString(provider.MetadataRegion)
	legacy := cfg.BaseURL
	if strings.HasPrefix(legacy, "http://") || strings.HasPrefix(legacy, "https://") {
		// A custom endpoint — the region must come from metadata, otherwise
		// default to us-central1.
		baseURL = strings.TrimSuffix(legacy, "/")
		if region == "" {
			region = "us-central1"
		}
	} else if region == "" {
		// Legacy convention: base_url carries the region.
		region = legacy
	}
	if region == "" {
		region = "us-central1"
	}
	if baseURL == "" {
		baseURL = "https://" + region + "-aiplatform.googleapis.com"
	}

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("vertexai: api_key (service account JSON) is required")
	}
	var sa serviceAccount
	if err := json.Unmarshal([]byte(cfg.APIKey), &sa); err != nil {
		return nil, fmt.Errorf("vertexai: api_key must be a service account JSON: %w", err)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, fmt.Errorf("vertexai: service account JSON is missing client_email or private_key")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	var key *rsa.PrivateKey
	if block, _ := pem.Decode([]byte(sa.PrivateKey)); block != nil {
		if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
			if rsaKey, ok := parsed.(*rsa.PrivateKey); ok {
				key = rsaKey
			}
		}
	}
	if key == nil {
		return nil, fmt.Errorf("vertexai: service account private_key is not a valid RSA PKCS#8 key")
	}
	project := cfg.MetadataString(provider.MetadataProject)
	if project == "" {
		project = sa.ProjectID
	}
	hc := httpClient
	if hc == nil {
		hc = provider.NewHTTPClient(120 * time.Second)
	}

	return &Client{
		id:          cfg.ID,
		name:        cfg.Name,
		baseURL:     baseURL,
		region:      region,
		project:     project,
		clientEmail: sa.ClientEmail,
		tokenURI:    sa.TokenURI,
		privateKey:  key,
		httpClient:  hc,
	}, nil
}

func (c *Client) ID() string                  { return c.id }
func (c *Client) Name() string                { return c.name }
func (c *Client) Type() provider.ProviderType { return provider.ProviderTypeVertexAI }

// Capabilities reports the feature set declared in docs/CAPABILITY-MATRIX.md
// for Vertex AI (Chat/Stream/Tools/Vision/JSONMode/Embeddings).
func (c *Client) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Chat:       true,
		Stream:     true,
		Tools:      true,
		Vision:     true,
		JSONMode:   true,
		Embeddings: true,
	}
}

func (c *Client) modelURL(model, action string) string {
	return fmt.Sprintf("%s/v1beta1/projects/%s/locations/%s/publishers/google/models/%s:%s",
		c.baseURL, c.project, c.region, model, action)
}

// oauthToken returns a cached OAuth2 token, minting one from the service
// account JWT when expired or absent.
func (c *Client) oauthToken(ctx context.Context) (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry.Add(-time.Minute)) {
		return c.accessToken, nil
	}
	if c.privateKey == nil || c.clientEmail == "" {
		return "", fmt.Errorf("vertexai: invalid service account credentials")
	}

	now := time.Now()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{
		"iss":   c.clientEmail,
		"scope": cloudPlatformScope,
		"aud":   c.tokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	})
	signingInput := header + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("vertexai: sign jwt: %w", err)
	}
	assertion := signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)

	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", assertion)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("vertexai: token request: %w", err)
	}
	defer resp.Body.Close()
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("vertexai: token decode: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("vertexai: token response missing access_token")
	}
	ttl := time.Duration(tokenResp.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = time.Hour
	}
	c.accessToken = tokenResp.AccessToken
	c.tokenExpiry = time.Now().Add(ttl)
	return c.accessToken, nil
}

// --- Gemini protocol types (mirrors the gemini adapter wire format) ---

type inlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type functionCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type functionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type part struct {
	Text             string            `json:"text,omitempty"`
	InlineData       *inlineData       `json:"inlineData,omitempty"`
	FunctionCall     *functionCall     `json:"functionCall,omitempty"`
	FunctionResponse *functionResponse `json:"functionResponse,omitempty"`
}

type content struct {
	Role  string `json:"role"`
	Parts []part `json:"parts"`
}

type generationConfig struct {
	Temperature      *float64 `json:"temperature,omitempty"`
	MaxOutTokens     *int     `json:"maxOutputTokens,omitempty"`
	ResponseMimeType string   `json:"responseMimeType,omitempty"`
}

type geminiRequest struct {
	Contents          []content         `json:"contents"`
	SystemInstruction *content          `json:"systemInstruction,omitempty"`
	Tools             []geminiTool      `json:"tools,omitempty"`
	GenerationConfig  *generationConfig `json:"generationConfig,omitempty"`
}

type geminiTool struct {
	FunctionDeclarations []functionDeclaration `json:"functionDeclarations"`
}

type functionDeclaration struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type geminiResponse struct {
	Candidates    []candidate `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

type candidate struct {
	Content      content `json:"content"`
	FinishReason string  `json:"finishReason"`
}

func transformRequest(req *provider.ChatRequest) geminiRequest {
	var contents []content
	var systemInst *content
	for _, m := range req.Messages {
		role := m.Role
		if role == "assistant" {
			role = "model"
		} else if role == "tool" {
			role = "user"
		}
		var parts []part
		if len(m.Parts) > 0 {
			for _, p := range m.Parts {
				if p.Type == "text" && p.Text != "" {
					parts = append(parts, part{Text: p.Text})
				} else if p.Type == "image_url" && p.ImageURL != nil && strings.HasPrefix(p.ImageURL.URL, "data:") {
					idx := strings.Index(p.ImageURL.URL, ";base64,")
					if idx > 0 {
						parts = append(parts, part{InlineData: &inlineData{
							MimeType: strings.TrimPrefix(p.ImageURL.URL[:idx], "data:"),
							Data:     p.ImageURL.URL[idx+8:],
						}})
					}
				}
			}
		}
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			for _, tc := range m.ToolCalls {
				var args map[string]any
				if tc.Function.Arguments != "" {
					_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
				}
				if args == nil {
					args = map[string]any{}
				}
				parts = append(parts, part{FunctionCall: &functionCall{Name: tc.Function.Name, Args: args}})
			}
		}
		if m.Role == "tool" {
			parts = append(parts, part{FunctionResponse: &functionResponse{
				Name: m.Name, Response: map[string]any{"result": m.Content},
			}})
		}
		if len(parts) == 0 && m.Content != "" {
			parts = append(parts, part{Text: m.Content})
		}
		if m.Role == "system" {
			systemInst = &content{Role: "system", Parts: parts}
			continue
		}
		contents = append(contents, content{Role: role, Parts: parts})
	}

	genCfg := &generationConfig{Temperature: req.Temperature, MaxOutTokens: req.MaxTokens}
	if req.ResponseFormat != nil && req.ResponseFormat.Type == "json_object" {
		genCfg.ResponseMimeType = "application/json"
	}
	var tools []geminiTool
	if len(req.Tools) > 0 {
		var decls []functionDeclaration
		for _, t := range req.Tools {
			if t.Type == "function" {
				decls = append(decls, functionDeclaration{Name: t.Function.Name, Description: t.Function.Description, Parameters: t.Function.Parameters})
			}
		}
		if len(decls) > 0 {
			tools = append(tools, geminiTool{FunctionDeclarations: decls})
		}
	}
	return geminiRequest{Contents: contents, SystemInstruction: systemInst, Tools: tools, GenerationConfig: genCfg}
}

func parseChatResponse(gemResp *geminiResponse, model string) *provider.ChatResponse {
	text := ""
	var toolCalls []provider.ToolCall
	if len(gemResp.Candidates) > 0 {
		for _, p := range gemResp.Candidates[0].Content.Parts {
			if p.Text != "" {
				text += p.Text
			}
			if p.FunctionCall != nil {
				args, _ := json.Marshal(p.FunctionCall.Args)
				toolCalls = append(toolCalls, provider.ToolCall{
					ID: fmt.Sprintf("call_%s", p.FunctionCall.Name), Type: "function",
					Function: provider.FunctionCall{Name: p.FunctionCall.Name, Arguments: string(args)},
				})
			}
		}
	}
	finish := "stop"
	if len(gemResp.Candidates) > 0 && gemResp.Candidates[0].FinishReason != "" {
		finish = strings.ToLower(gemResp.Candidates[0].FinishReason)
	}
	return &provider.ChatResponse{
		ID:    fmt.Sprintf("chatcmpl-%s", model),
		Model: model,
		Choices: []provider.Choice{
			{Index: 0, Message: provider.ChatMessage{Role: "assistant", Content: text, ToolCalls: toolCalls}, FinishReason: finish},
		},
		Usage: provider.Usage{
			PromptTokens:     gemResp.UsageMetadata.PromptTokenCount,
			CompletionTokens: gemResp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      gemResp.UsageMetadata.TotalTokenCount,
		},
	}
}

func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	token, err := c.oauthToken(ctx)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(transformRequest(req))
	if err != nil {
		return nil, fmt.Errorf("vertexai: marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.modelURL(model, "generateContent"), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("vertexai: generateContent failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "vertexai_error",
			fmt.Sprintf("vertexai error (%d): %s", resp.StatusCode, string(body)), nil)
	}
	var gemResp geminiResponse
	if err := json.Unmarshal(body, &gemResp); err != nil {
		return nil, fmt.Errorf("vertexai: decode response: %w", err)
	}
	if gemResp.Error != nil {
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "vertexai_error", gemResp.Error.Message, nil)
	}
	return parseChatResponse(&gemResp, model), nil
}

func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	token, err := c.oauthToken(ctx)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(transformRequest(req))
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.modelURL(model, "streamGenerateContent?alt=sse"), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("vertexai: stream failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "vertexai_stream_error",
			fmt.Sprintf("vertexai stream error (%d): %s", resp.StatusCode, string(b)), nil)
	}

	ch := make(chan provider.StreamEvent, 64)
	go func() {
		defer close(ch)
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			line = strings.TrimPrefix(line, "data:")
			line = strings.TrimSpace(line)
			if line == "" || line == "[DONE]" || !strings.HasPrefix(line, "{") {
				continue
			}
			var chunk geminiResponse
			if err := json.Unmarshal([]byte(line), &chunk); err != nil {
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
						args, _ := json.Marshal(p.FunctionCall.Args)
						toolCalls = append(toolCalls, provider.ToolCall{
							ID: fmt.Sprintf("call_%s", p.FunctionCall.Name), Type: "function",
							Function: provider.FunctionCall{Name: p.FunctionCall.Name, Arguments: string(args)},
						})
					}
				}
			}
			ev := provider.StreamEvent{Content: text, ToolCalls: toolCalls}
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
	}()
	return ch, nil
}

func (c *Client) Embeddings(ctx context.Context, req *provider.EmbeddingRequest) (*provider.EmbeddingResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	token, err := c.oauthToken(ctx)
	if err != nil {
		return nil, err
	}
	data := make([]provider.EmbeddingData, 0, len(req.Input))
	for idx, text := range req.Input {
		body, _ := json.Marshal(map[string]any{
			"content": map[string]any{"parts": []map[string]any{{"text": text}}},
		})
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.modelURL(model, "embedContent"), bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+token)
		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			return nil, err
		}
		respBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "vertexai_embed_error", string(respBytes), nil)
		}
		var emb struct {
			Embedding struct {
				Values []float64 `json:"values"`
			} `json:"embedding"`
		}
		if err := json.Unmarshal(respBytes, &emb); err != nil {
			return nil, err
		}
		data = append(data, provider.EmbeddingData{Object: "embedding", Embedding: emb.Embedding.Values, Index: idx})
	}
	return &provider.EmbeddingResponse{Object: "list", Data: data, Model: model}, nil
}

var _ provider.Provider = (*Client)(nil)

func (c *Client) Rerank(ctx context.Context, req *provider.RerankRequest) (*provider.RerankResponse, error) {
	return nil, fmt.Errorf("vertexai: rerank not supported")
}
