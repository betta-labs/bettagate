package provider

import (
	"net/http"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type Transformer interface {
	// SetupHeaders injects vendor specific auth and context headers (Authorization, x-api-key, etc.)
	SetupHeaders(req *http.Request, apiKey string)

	// TransformRequest converts standard ChatRequest to vendor payload (injecting stream_options: {include_usage: true})
	TransformRequest(req *ChatRequest) ([]byte, error)

	// TransformResponse parses non-streaming HTTP response body into standard ChatResponse
	TransformResponse(respBody []byte, statusCode int) (*ChatResponse, error)

	// TransformStreamChunk parses a single SSE line into StreamEvent, extracting delta content & Usage
	TransformStreamChunk(chunk []byte) (*StreamEvent, error)

	// NormalizeError maps upstream 4xx/5xx HTTP errors into normalized GatewayError with retry/rate-limit flags
	NormalizeError(statusCode int, respBody []byte) *normalize.GatewayError
}
