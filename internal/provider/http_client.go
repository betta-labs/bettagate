package provider

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/betta-labs/bettagate/internal/observability"
	"golang.org/x/net/proxy"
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

// ParseAndBuildHTTPClient validates an outbound proxy URL (http, https, socks5,
// or socks5h) and constructs a dedicated *http.Client with tracing preserved.
// Returns (nil, nil) when proxyURL is empty.
func ParseAndBuildHTTPClient(proxyURL string, timeout time.Duration) (*http.Client, error) {
	trimmed := strings.TrimSpace(proxyURL)
	if trimmed == "" {
		return nil, nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy url: %w", err)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("invalid proxy url: host is required")
	}

	transport := defaultTransport()
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https":
		transport.Proxy = http.ProxyURL(u)
	case "socks5", "socks5h":
		socksURL := *u
		socksURL.Scheme = "socks5"
		baseDialer := &net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}
		dialer, derr := proxy.FromURL(&socksURL, baseDialer)
		if derr != nil {
			return nil, fmt.Errorf("invalid socks5 proxy url: %w", derr)
		}
		transport.Proxy = nil
		if ctxDialer, ok := dialer.(proxy.ContextDialer); ok {
			transport.DialContext = ctxDialer.DialContext
		} else {
			transport.Dial = dialer.Dial
		}
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q (allowed: http, https, socks5, socks5h)", u.Scheme)
	}

	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	return &http.Client{
		Transport: &tracingTransport{base: transport},
		Timeout:   timeout,
	}, nil
}

// MaskProxyURL redacts any embedded password in a proxy URL while keeping
// scheme, username, and host:port visible for operator diagnostics.
func MaskProxyURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "***"
	}
	if u.User != nil {
		if _, hasPass := u.User.Password(); hasPass {
			u.User = url.UserPassword(u.User.Username(), "__BETTA_MASK__")
			return strings.Replace(u.String(), "__BETTA_MASK__", "***", 1)
		}
	}
	return u.String()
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
