package provider

import (
	"net"
	"net/http"
	"sync"
	"time"
)

var (
	sharedHTTPClient *http.Client
	onceClient       sync.Once
)

// GetSharedHTTPClient returns a global connection-pooled http.Client designed for high-concurrency LLM outbound proxies.
func GetSharedHTTPClient() *http.Client {
	onceClient.Do(func() {
		transport := &http.Transport{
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

		sharedHTTPClient = &http.Client{
			Transport: transport,
			Timeout:   300 * time.Second, // Long timeout to accommodate slow LLM generations
		}
	})
	return sharedHTTPClient
}
