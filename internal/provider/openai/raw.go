package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/betta-labs/bettagate/internal/provider"
)

// RawResponses proxies the OpenAI Responses API (/v1/responses) transparently,
// replacing the client-facing model alias with the resolved upstream model.
func (c *Client) RawResponses(ctx context.Context, req *provider.RawRequest) (*provider.RawResponse, error) {
	model := req.UpstreamModel
	if model == "" {
		model = req.Model
	}
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil, fmt.Errorf("openai: decode responses body: %w", err)
	}
	payload["model"] = model
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("openai: encode responses body: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/responses", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("openai: build responses request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: responses request failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(resp.Body)
		return nil, c.transformer.NormalizeError(resp.StatusCode, buf.Bytes())
	}
	return &provider.RawResponse{
		Body:        resp.Body,
		ContentType: resp.Header.Get("Content-Type"),
		StatusCode:  resp.StatusCode,
	}, nil
}

var _ provider.RawResponsesProvider = (*Client)(nil)
