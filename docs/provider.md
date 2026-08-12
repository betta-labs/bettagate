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
