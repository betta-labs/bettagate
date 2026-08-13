package routing

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	DefaultProbeInterval = 60 * time.Second
	DefaultProbeTimeout  = 5 * time.Second
	defaultHealthTTL     = 30 * time.Second
)

// HealthStateStore shares provider health across gateway replicas so a probe
// failure observed by one instance routes traffic away on all of them.
type HealthStateStore interface {
	SetProviderHealth(providerID string, healthy bool, ttl time.Duration)
	IsProviderHealthDown(providerID string) bool
}

// HealthProber manages background prober goroutines that periodically test upstream provider health.
type HealthProber struct {
	interval    time.Duration
	timeout     time.Duration
	httpClient  *http.Client
	breakers    *CircuitBreakerRegistry
	healthStore HealthStateStore
	healthTTL   time.Duration

	mu        sync.RWMutex
	providers map[string]string // providerID -> baseURL
	stopCh    chan struct{}
}

func NewHealthProber(
	interval, timeout time.Duration,
	breakers *CircuitBreakerRegistry,
	httpClient *http.Client,
) *HealthProber {
	if interval <= 0 {
		interval = DefaultProbeInterval
	}
	if timeout <= 0 {
		timeout = DefaultProbeTimeout
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	return &HealthProber{
		interval:   interval,
		timeout:    timeout,
		httpClient: httpClient,
		breakers:   breakers,
		healthTTL:  defaultHealthTTL,
		providers:  make(map[string]string),
		stopCh:     make(chan struct{}),
	}
}

// SetHealthStore attaches a shared health state store (e.g. Redis).
func (hp *HealthProber) SetHealthStore(store HealthStateStore) {
	hp.healthStore = store
}

// RegisterProvider registers or updates an upstream provider's base URL for active health probing.
func (hp *HealthProber) RegisterProvider(id, baseURL string) {
	if id == "" || baseURL == "" {
		return
	}
	hp.mu.Lock()
	defer hp.mu.Unlock()
	hp.providers[id] = baseURL
}

// Start launches the background health probing ticker loop.
func (hp *HealthProber) Start(ctx context.Context) {
	ticker := time.NewTicker(hp.interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				hp.probeAll(ctx)
			case <-hp.stopCh:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// Stop terminates the background ticker loop.
func (hp *HealthProber) Stop() {
	select {
	case <-hp.stopCh:
	default:
		close(hp.stopCh)
	}
}

func (hp *HealthProber) probeAll(parentCtx context.Context) {
	hp.mu.RLock()
	targets := make(map[string]string, len(hp.providers))
	for id, url := range hp.providers {
		targets[id] = url
	}
	hp.mu.RUnlock()

	var wg sync.WaitGroup
	for id, baseURL := range targets {
		wg.Add(1)
		go func(pID, url string) {
			defer wg.Done()
			hp.ProbeSingle(parentCtx, pID, url)
		}(id, baseURL)
	}
	wg.Wait()
}

// ProbeSingle executes a lightweight GET probe request against an upstream provider's models endpoint.
func (hp *HealthProber) ProbeSingle(parentCtx context.Context, providerID, baseURL string) {
	ctx, cancel := context.WithTimeout(parentCtx, hp.timeout)
	defer cancel()

	url := strings.TrimRight(baseURL, "/") + "/models"
	if !strings.HasSuffix(strings.TrimRight(baseURL, "/"), "/v1") {
		url = strings.TrimRight(baseURL, "/") + "/v1/models"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		hp.recordHealth(providerID, false)
		if hp.breakers != nil {
			hp.breakers.Get(providerID).RecordFailure(http.StatusInternalServerError)
		}
		return
	}

	resp, err := hp.httpClient.Do(req)
	if err != nil {
		hp.recordHealth(providerID, false)
		if hp.breakers != nil {
			hp.breakers.Get(providerID).RecordFailure(http.StatusGatewayTimeout)
		}
		return
	}
	_ = resp.Body.Close()

	if hp.breakers != nil {
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			hp.breakers.Get(providerID).RecordSuccess()
		} else {
			hp.breakers.Get(providerID).RecordFailure(resp.StatusCode)
		}
	}
	hp.recordHealth(providerID, resp.StatusCode >= 200 && resp.StatusCode < 400)
}

func (hp *HealthProber) recordHealth(providerID string, healthy bool) {
	if hp.healthStore != nil {
		hp.healthStore.SetProviderHealth(providerID, healthy, hp.healthTTL)
	}
}
