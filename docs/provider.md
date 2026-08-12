# BettaGate Provider Integration Guide

Upstream provider adapters implement the `provider.Provider` Go interface:

```go
type Provider interface {
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	ChatStream(ctx context.Context, req *ChatRequest) (io.ReadCloser, error)
}
```

To add a new LLM provider adapter:
1. Implement `provider.Provider` in `internal/provider/<provider_name>`.
2. Register the provider constructor in `internal/provider/factory.go`.
3. Add tests verifying protocol conversion and error mapping.

## AWS Bedrock

- Credential format: `accessKey:secretKey` or `accessKey:secretKey:sessionToken`
  (temporary credentials). Requests are signed with AWS Signature V4
  (`bedrock` service, region defaults to `us-east-1`).
- Non-streaming uses the Converse API; streaming uses `ConverseStream` and is
  normalized to OpenAI-style SSE (text deltas, tool calls, finish reason,
  usage metadata, error events).
- Set a custom endpoint (mock / private deployment) by passing a URL where the
  region would normally go, e.g. `NewClient(id, name, "http://localhost:9000", "ak:sk")`.
