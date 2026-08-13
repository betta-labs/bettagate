package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

// RawMessages proxies native Anthropic Messages API bodies (JSON or SSE)
// transparently. The client-facing model alias is replaced with the resolved
// upstream model id.
func (c *Client) RawMessages(ctx context.Context, req *provider.RawRequest, path string) (*provider.RawResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	body, err := injectModel(req.Body, model)
	if err != nil {
		return nil, fmt.Errorf("anthropic: inject model: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("anthropic: build raw request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic: raw request failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(resp.Body)
		return nil, normalize.NewGatewayError(resp.StatusCode, "api_error", "upstream_error",
			fmt.Sprintf("anthropic raw API error (%d): %s", resp.StatusCode, buf.String()), nil)
	}
	return &provider.RawResponse{
		Body:        resp.Body,
		ContentType: resp.Header.Get("Content-Type"),
		StatusCode:  resp.StatusCode,
	}, nil
}

func injectModel(raw []byte, model string) ([]byte, error) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	payload["model"] = model
	return json.Marshal(payload)
}

var _ provider.RawMessagesProvider = (*Client)(nil)
