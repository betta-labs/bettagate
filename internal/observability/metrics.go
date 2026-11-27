package observability

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// MetricLabels represents a map of Prometheus labels for dimension filtering.
type MetricLabels map[string]string

func (l MetricLabels) String() string {
	if len(l) == 0 {
		return ""
	}
	keys := make([]string, 0, len(l))
	for k := range l {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteString("{")
	for i, k := range keys {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf(`%s="%s"`, k, l[k]))
	}
	sb.WriteString("}")
	return sb.String()
}

// Metrics Engine for BettaGate Enterprise Gateway
type Metrics struct {
	mu sync.RWMutex

	// Counters
	requestsTotal        *CounterVector
	blockedRequestsTotal *CounterVector
	tokensTotal          *CounterVector
	costTotal            *CounterVector
	cacheHits            *CounterVector
	cacheMisses          *CounterVector

	// Gauges
	activeRequests *GaugeVector
	circuitState   *GaugeVector

	// Histograms (Bucketed in milliseconds)
	requestDurationMs *HistogramVector
	ttftMs            *HistogramVector
}

type CounterVector struct {
	mu     sync.RWMutex
	values map[string]*atomic.Uint64
}

func newCounterVector() *CounterVector {
	return &CounterVector{values: make(map[string]*atomic.Uint64)}
}

func (cv *CounterVector) Add(labels MetricLabels, val uint64) {
	key := labels.String()
	cv.mu.RLock()
	c, ok := cv.values[key]
	cv.mu.RUnlock()

	if !ok {
		cv.mu.Lock()
		c, ok = cv.values[key]
		if !ok {
			c = &atomic.Uint64{}
			cv.values[key] = c
		}
		cv.mu.Unlock()
	}
	c.Add(val)
}

type GaugeVector struct {
	mu     sync.RWMutex
	values map[string]*atomic.Int64
}

func newGaugeVector() *GaugeVector {
	return &GaugeVector{values: make(map[string]*atomic.Int64)}
}

func (gv *GaugeVector) Inc(labels MetricLabels) {
	gv.Add(labels, 1)
}

func (gv *GaugeVector) Dec(labels MetricLabels) {
	gv.Add(labels, -1)
}

func (gv *GaugeVector) Add(labels MetricLabels, val int64) {
	key := labels.String()
	gv.mu.RLock()
	g, ok := gv.values[key]
	gv.mu.RUnlock()

	if !ok {
		gv.mu.Lock()
		g, ok = gv.values[key]
		if !ok {
			g = &atomic.Int64{}
			gv.values[key] = g
		}
		gv.mu.Unlock()
	}
	g.Add(val)
}

type HistogramVector struct {
	mu      sync.RWMutex
	buckets []float64
	values  map[string]*Histogram
}

type Histogram struct {
	mu           sync.RWMutex
	count        atomic.Uint64
	sum          atomic.Uint64 // stored in millisecond integer precision
	bucketCounts []atomic.Uint64
}

func newHistogramVector(buckets []float64) *HistogramVector {
	return &HistogramVector{
		buckets: buckets,
		values:  make(map[string]*Histogram),
	}
}

func (hv *HistogramVector) Observe(labels MetricLabels, val float64) {
	key := labels.String()
	hv.mu.RLock()
	h, ok := hv.values[key]
	hv.mu.RUnlock()

	if !ok {
		hv.mu.Lock()
		h, ok = hv.values[key]
		if !ok {
			h = &Histogram{
				bucketCounts: make([]atomic.Uint64, len(hv.buckets)),
			}
			hv.values[key] = h
		}
		hv.mu.Unlock()
	}

	h.count.Add(1)
	h.sum.Add(uint64(val))

	for i, b := range hv.buckets {
		if val <= b {
			h.bucketCounts[i].Add(1)
		}
	}
}

var globalMetrics = NewMetrics()

func NewMetrics() *Metrics {
	// Standard Millisecond Histogram Buckets: [5ms, 10ms, 25ms, 50ms, 100ms, 250ms, 500ms, 1000ms, 2500ms, 5000ms, 10000ms, +Inf]
	buckets := []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000}

	return &Metrics{
		requestsTotal:        newCounterVector(),
		blockedRequestsTotal: newCounterVector(),
		tokensTotal:          newCounterVector(),
		costTotal:            newCounterVector(),
		cacheHits:            newCounterVector(),
		cacheMisses:          newCounterVector(),
		activeRequests:       newGaugeVector(),
		circuitState:         newGaugeVector(),
		requestDurationMs:    newHistogramVector(buckets),
		ttftMs:               newHistogramVector(buckets),
	}
}

func DefaultMetrics() *Metrics {
	return globalMetrics
}

// RecordRequest increments the gateway requests counter metric.
func (m *Metrics) RecordRequest(provider, model, statusCode, errorType string) {
	if errorType == "" {
		errorType = "none"
	}
	m.requestsTotal.Add(MetricLabels{
		"provider":    provider,
		"model":       model,
		"status_code": statusCode,
		"error_type":  errorType,
	}, 1)
}

// RecordBlocked increments the gateway blocked requests counter metric.
// reason can be "pii", "guardrail_prompt_injection", "budget_exceeded", "rpm_exceeded", "tpm_exceeded", "concurrency_exceeded".
func (m *Metrics) RecordBlocked(reason, model string) {
	if reason == "" {
		reason = "unknown"
	}
	if model == "" {
		model = "default"
	}
	m.blockedRequestsTotal.Add(MetricLabels{
		"reason": reason,
		"model":  model,
	}, 1)
}

// ObserveLatency records request processing duration in milliseconds.
func (m *Metrics) ObserveLatency(provider, model, statusCode string, latencyMs float64) {
	m.requestDurationMs.Observe(MetricLabels{
		"provider":    provider,
		"model":       model,
		"status_code": statusCode,
	}, latencyMs)
}

// ObserveTTFT records Time-To-First-Token in milliseconds for SSE streams.
func (m *Metrics) ObserveTTFT(provider, model string, ttftMs float64) {
	m.ttftMs.Observe(MetricLabels{
		"provider": provider,
		"model":    model,
	}, ttftMs)
}

// AddTokens increments total prompt or completion token count.
func (m *Metrics) AddTokens(provider, model, tokenType string, count uint64) {
	m.tokensTotal.Add(MetricLabels{
		"provider":   provider,
		"model":      model,
		"token_type": tokenType,
	}, count)
}

// AddCost increments total estimated spending cost in specified currency.
func (m *Metrics) AddCost(provider, model, currency string, costUSD float64) {
	// Represent cost in micro-dollars (1/1000000 USD) for integer precision
	microUSD := uint64(costUSD * 1000000.0)
	m.costTotal.Add(MetricLabels{
		"provider": provider,
		"model":    model,
		"currency": currency,
	}, microUSD)
}

// RecordCacheHit increments the semantic cache hit counter for a model.
func (m *Metrics) RecordCacheHit(model string) {
	m.cacheHits.Add(MetricLabels{"model": model}, 1)
}

// RecordCacheMiss increments the semantic cache miss counter for a model.
func (m *Metrics) RecordCacheMiss(model string) {
	m.cacheMisses.Add(MetricLabels{"model": model}, 1)
}

// IncActiveRequests increments currently in-flight requests.
func (m *Metrics) IncActiveRequests(provider, model string) {
	m.activeRequests.Inc(MetricLabels{
		"provider": provider,
		"model":    model,
	})
}

// DecActiveRequests decrements in-flight requests on completion.
func (m *Metrics) DecActiveRequests(provider, model string) {
	m.activeRequests.Dec(MetricLabels{
		"provider": provider,
		"model":    model,
	})
}

// RecordCircuitState records the 3-state circuit breaker value (0=closed, 1=open, 2=half-open).
func (m *Metrics) RecordCircuitState(provider string, stateVal int64) {
	m.circuitState.Add(MetricLabels{
		"provider": provider,
	}, stateVal)
}

// RenderPrometheusText generates compliant Prometheus Text Format (0.0.4) output for /metrics endpoint.
func (m *Metrics) RenderPrometheusText() string {
	var sb strings.Builder
	now := time.Now().UnixNano() / int64(time.Millisecond)

	// HELP and TYPE definitions
	sb.WriteString("# HELP gateway_requests_total Total number of proxy requests handled by BettaGate.\n")
	sb.WriteString("# TYPE gateway_requests_total counter\n")
	m.requestsTotal.mu.RLock()
	for labelsStr, counter := range m.requestsTotal.values {
		sb.WriteString(fmt.Sprintf("gateway_requests_total%s %d %d\n", labelsStr, counter.Load(), now))
	}
	m.requestsTotal.mu.RUnlock()

	sb.WriteString("# HELP gateway_blocked_requests_total Total number of requests blocked by security, PII or quota governance.\n")
	sb.WriteString("# TYPE gateway_blocked_requests_total counter\n")
	m.blockedRequestsTotal.mu.RLock()
	for labelsStr, counter := range m.blockedRequestsTotal.values {
		sb.WriteString(fmt.Sprintf("gateway_blocked_requests_total%s %d %d\n", labelsStr, counter.Load(), now))
	}
	m.blockedRequestsTotal.mu.RUnlock()

	sb.WriteString("# HELP gateway_tokens_total Total tokens processed by gateway.\n")
	sb.WriteString("# TYPE gateway_tokens_total counter\n")
	m.tokensTotal.mu.RLock()
	for labelsStr, counter := range m.tokensTotal.values {
		sb.WriteString(fmt.Sprintf("gateway_tokens_total%s %d %d\n", labelsStr, counter.Load(), now))
	}
	m.tokensTotal.mu.RUnlock()

	sb.WriteString("# HELP gateway_cost_total Total estimated cost in micro-dollars.\n")
	sb.WriteString("# TYPE gateway_cost_total counter\n")
	m.costTotal.mu.RLock()
	for labelsStr, counter := range m.costTotal.values {
		sb.WriteString(fmt.Sprintf("gateway_cost_total%s %d %d\n", labelsStr, counter.Load(), now))
	}
	m.costTotal.mu.RUnlock()

	sb.WriteString("# HELP gateway_cache_hits_total Semantic cache hits.\n")
	sb.WriteString("# TYPE gateway_cache_hits_total counter\n")
	m.cacheHits.mu.RLock()
	for labelsStr, counter := range m.cacheHits.values {
		sb.WriteString(fmt.Sprintf("gateway_cache_hits_total%s %d %d\n", labelsStr, counter.Load(), now))
	}
	m.cacheHits.mu.RUnlock()

	sb.WriteString("# HELP gateway_cache_misses_total Semantic cache misses.\n")
	sb.WriteString("# TYPE gateway_cache_misses_total counter\n")
	m.cacheMisses.mu.RLock()
	for labelsStr, counter := range m.cacheMisses.values {
		sb.WriteString(fmt.Sprintf("gateway_cache_misses_total%s %d %d\n", labelsStr, counter.Load(), now))
	}
	m.cacheMisses.mu.RUnlock()

	sb.WriteString("# HELP gateway_active_requests Currently active in-flight requests.\n")
	sb.WriteString("# TYPE gateway_active_requests gauge\n")
	m.activeRequests.mu.RLock()
	for labelsStr, gauge := range m.activeRequests.values {
		sb.WriteString(fmt.Sprintf("gateway_active_requests%s %d %d\n", labelsStr, gauge.Load(), now))
	}
	m.activeRequests.mu.RUnlock()

	sb.WriteString("# HELP gateway_circuit_state Current circuit breaker state (0=closed, 1=open, 2=half-open).\n")
	sb.WriteString("# TYPE gateway_circuit_state gauge\n")
	m.circuitState.mu.RLock()
	for labelsStr, gauge := range m.circuitState.values {
		sb.WriteString(fmt.Sprintf("gateway_circuit_state%s %d %d\n", labelsStr, gauge.Load(), now))
	}
	m.circuitState.mu.RUnlock()

	sb.WriteString("# HELP gateway_request_duration_ms Request latency in milliseconds.\n")
	sb.WriteString("# TYPE gateway_request_duration_ms histogram\n")
	m.renderHistogramVector(&sb, m.requestDurationMs, "gateway_request_duration_ms", now)

	sb.WriteString("# HELP gateway_ttft_ms Time To First Token latency in milliseconds.\n")
	sb.WriteString("# TYPE gateway_ttft_ms histogram\n")
	m.renderHistogramVector(&sb, m.ttftMs, "gateway_ttft_ms", now)

	return sb.String()
}

func (m *Metrics) renderHistogramVector(sb *strings.Builder, hv *HistogramVector, metricName string, now int64) {
	hv.mu.RLock()
	defer hv.mu.RUnlock()

	for labelsStr, hist := range hv.values {
		baseLabels := strings.TrimSuffix(strings.TrimPrefix(labelsStr, "{"), "}")

		for i, b := range hv.buckets {
			lbls := fmt.Sprintf(`{%s,le="%g"}`, baseLabels, b)
			if baseLabels == "" {
				lbls = fmt.Sprintf(`{le="%g"}`, b)
			}
			sb.WriteString(fmt.Sprintf("%s_bucket%s %d %d\n", metricName, lbls, hist.bucketCounts[i].Load(), now))
		}

		lblsInf := fmt.Sprintf(`{%s,le="+Inf"}`, baseLabels)
		if baseLabels == "" {
			lblsInf = `{le="+Inf"}`
		}
		sb.WriteString(fmt.Sprintf("%s_bucket%s %d %d\n", metricName, lblsInf, hist.count.Load(), now))
		sb.WriteString(fmt.Sprintf("%s_sum%s %d %d\n", metricName, labelsStr, hist.sum.Load(), now))
		sb.WriteString(fmt.Sprintf("%s_count%s %d %d\n", metricName, labelsStr, hist.count.Load(), now))
	}
}

// HTTPHandler returns an HTTP HandlerFunc serving the /metrics Endpoint.
func (m *Metrics) HTTPHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(m.RenderPrometheusText()))
	}
}
