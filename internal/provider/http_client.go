package provider

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/observability"
)

var (
	sharedHTTPClient *http.Client
	onceClient       sync.Once
)

// GetSharedHTTPClient returns a global connection-pooled http.Client designed for high-concurrency LLM outbound proxies.
func GetSharedHTTPClient() *http.Client {
	onceClient.Do(func() {
		sharedHTTPClient = &http.Client{
			Transport: &tracingTransport{base: defaultTransport()},
			Timeout:   300 * time.Second, // Long timeout to accommodate slow LLM generations
		}
	})
	return sharedHTTPClient
}

// NewHTTPClient returns an http.Client with BettaGate's default connection
// pool and a tracing transport that injects the W3C traceparent header from
// the request context into upstream calls. Adapters with per-provider clients
// (DeepSeek, Azure, Bedrock, Qianfan) use this so traces propagate end-to-end.
func NewHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	return &http.Client{
		Transport: &tracingTransport{base: defaultTransport()},
		Timeout:   timeout,
	}
}

func defaultTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          200,
		MaxIdleConnsPerHost:   50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

// tracingTransport injects the W3C traceparent header into outbound requests
// when the request context carries BettaGate trace context, so traces span
// from client -> gateway -> upstream provider.
type tracingTransport struct {
	base http.RoundTripper
}

func (t *tracingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil {
		return t.base.RoundTrip(req)
	}
	r := req.Clone(req.Context())
	if traceID, ok := req.Context().Value(observability.TraceIDContextKey).(string); ok && traceID != "" {
		spanID, _ := req.Context().Value(observability.SpanIDContextKey).(string)
		if spanID == "" {
			spanID = observability.GenerateSpanID()
		}
		r.Header.Set(observability.W3CTraceParentHeader, "00-"+traceID+"-"+spanID+"-01")
	}
	return t.base.RoundTrip(r)
}
