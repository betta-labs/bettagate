package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/domain/usage"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/routing"
)

// RawCall invokes a provider's native protocol method for a resolved target.
type RawCall func(prov provider.Provider, upstreamModel string) (*provider.RawResponse, error)

// SupportsRawTarget reports whether at least one healthy resolved target for
// model natively implements the requested raw protocol (without requiring
// cross-dialect schema translation).
func (p *DataPipeline) SupportsRawTarget(ctx context.Context, pCtx *PipelineContext, model, kind string) bool {
	if p == nil || pCtx == nil || pCtx.OrgID == "" || model == "" {
		return false
	}
	route, err := p.resolveRoute(ctx, pCtx, model)
	if err != nil {
		return false
	}
	for _, target := range p.getOrderedTargets(route) {
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			continue
		}
		prov, lerr := p.lookupProvider(target.ProviderID, model)
		if lerr != nil {
			continue
		}
		switch kind {
		case "anthropic_messages", "anthropic_count_tokens":
			if _, ok := prov.(provider.RawMessagesProvider); ok {
				return true
			}
		case "openai_responses":
			if _, ok := prov.(provider.RawResponsesProvider); ok {
				return true
			}
		}
	}
	return false
}

// ExecuteRaw routes a native protocol request (Anthropic Messages, OpenAI
// Responses) through the unified pipeline: governance checks, route resolution,
// same-model failover, circuit breaker, metrics, non-buffering usage extraction,
// and usage events.
func (p *DataPipeline) ExecuteRaw(ctx context.Context, pCtx *PipelineContext, model, kind string, call RawCall) (*provider.RawResponse, error) {
	start := time.Now()
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if model == "" {
		return nil, normalize.ErrMissingModel
	}
	if err := p.checkGovernance(pCtx, model); err != nil {
		p.recordBlocked(pCtx, model, err, time.Since(start).Milliseconds())
		return nil, err
	}
	route, err := p.resolveRoute(ctx, pCtx, model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	var lastErr error
	for _, target := range p.getOrderedTargets(route) {
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			continue
		}
		prov, lerr := p.lookupProvider(target.ProviderID, model)
		if lerr != nil {
			lastErr = lerr
			continue
		}
		resp, perr := call(prov, target.UpstreamModel)
		if perr == nil {
			p.breakers.Get(target.ProviderID).RecordSuccess()
			p.metrics.RecordRequest(prov.Name(), model, "200", "none")

			targetCopy := target
			if strings.Contains(strings.ToLower(resp.ContentType), "text/event-stream") {
				resp.Body = newRawSSEUsageTap(resp.Body, func(inTok, outTok int, ok bool) {
					p.recordRawUsage(ctx, pCtx, prov.Name(), &targetCopy, model, kind, inTok, outTok, ok, start)
				})
			} else if resp.Body != nil {
				rawBody, rerr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
				_ = resp.Body.Close()
				if rerr == nil {
					inTok, outTok, ok := parseRawJSONUsage(rawBody)
					p.recordRawUsage(ctx, pCtx, prov.Name(), &targetCopy, model, kind, inTok, outTok, ok, start)
					resp.Body = io.NopCloser(bytes.NewReader(rawBody))
				} else {
					p.recordRawUsage(ctx, pCtx, prov.Name(), &targetCopy, model, kind, 0, 0, false, start)
					resp.Body = io.NopCloser(bytes.NewReader(nil))
				}
			}
			return resp, nil
		}
		status := routing.ExtractStatusCode(perr)
		p.breakers.Get(target.ProviderID).RecordFailure(status)
		p.metrics.RecordRequest(prov.Name(), model, fmt.Sprintf("%d", status), "upstream_error")
		lastErr = perr
		if !routing.IsFailoverable(status) {
			p.emitErrorUsageEvent(pCtx, &target, model, perr, time.Since(start).Milliseconds())
			return nil, perr
		}
	}

	latencyMs := time.Since(start).Milliseconds()
	if lastErr != nil {
		p.emitErrorUsageEvent(pCtx, nil, model, lastErr, latencyMs)
		return nil, lastErr
	}
	p.emitErrorUsageEvent(pCtx, nil, model, normalize.ErrNoHealthyUpstream, latencyMs)
	return nil, normalize.NewGatewayError(http.StatusBadGateway, "api_error", "no_healthy_provider", "no healthy upstream provider targets available for model "+model, nil)
}

func (p *DataPipeline) recordRawUsage(
	ctx context.Context,
	pCtx *PipelineContext,
	provName string,
	target *routing.RouteTarget,
	model, kind string,
	inTok, outTok int,
	usageOK bool,
	start time.Time,
) {
	latencyMs := time.Since(start).Milliseconds()
	p.metrics.ObserveLatency(provName, model, "200", float64(latencyMs))

	total := inTok + outTok
	var estCost *float64
	if usageOK {
		p.metrics.AddTokens(provName, model, "prompt", uint64(inTok))
		p.metrics.AddTokens(provName, model, "completion", uint64(outTok))
		gwMiddleware.RecordTokens(ctx, total)
		estCost = p.estimateCost(ctx, pCtx.OrgID, target.ModelID, inTok, outTok, 1.0)
	}

	p.emitUsageEvent(&usage.UsageEvent{
		RequestID:      pCtx.RequestID,
		OrgID:          pCtx.OrgID,
		APIKeyID:       pCtx.APIKeyID,
		AppID:          pCtx.AppID,
		UserID:         pCtx.UserID,
		ProviderID:     &target.ProviderID,
		ModelID:        &target.ModelID,
		InputTokens:    inTok,
		OutputTokens:   outTok,
		TotalTokens:    total,
		UsageAvailable: usageOK,
		EstimatedCost:  estCost,
		LatencyMs:      &latencyMs,
		Status:         "success",
		Currency:       "USD",
		Metadata:       map[string]any{"protocol": kind},
		CreatedAt:      time.Now(),
	})
}

type rawUsagePayload struct {
	Usage *struct {
		InputTokens         int `json:"input_tokens"`
		OutputTokens        int `json:"output_tokens"`
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		CacheReadTokens     int `json:"cache_read_input_tokens"`
		CacheCreationTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage,omitempty"`
	Message *struct {
		Usage *struct {
			InputTokens         int `json:"input_tokens"`
			OutputTokens        int `json:"output_tokens"`
			CacheReadTokens     int `json:"cache_read_input_tokens"`
			CacheCreationTokens int `json:"cache_creation_input_tokens"`
		} `json:"usage,omitempty"`
	} `json:"message,omitempty"`
	Response *struct {
		Usage *struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage,omitempty"`
	} `json:"response,omitempty"`
}

func parseRawJSONUsage(data []byte) (inputTokens, outputTokens int, ok bool) {
	var p rawUsagePayload
	if err := json.Unmarshal(data, &p); err != nil {
		return 0, 0, false
	}
	if p.Usage != nil {
		in := p.Usage.InputTokens + p.Usage.CacheReadTokens + p.Usage.CacheCreationTokens
		if in == 0 {
			in = p.Usage.PromptTokens
		}
		out := p.Usage.OutputTokens
		if out == 0 {
			out = p.Usage.CompletionTokens
		}
		if in > 0 || out > 0 {
			return in, out, true
		}
	}
	if p.Message != nil && p.Message.Usage != nil {
		in := p.Message.Usage.InputTokens + p.Message.Usage.CacheReadTokens + p.Message.Usage.CacheCreationTokens
		out := p.Message.Usage.OutputTokens
		if in > 0 || out > 0 {
			return in, out, true
		}
	}
	if p.Response != nil && p.Response.Usage != nil {
		in := p.Response.Usage.InputTokens
		out := p.Response.Usage.OutputTokens
		if in > 0 || out > 0 {
			return in, out, true
		}
	}
	return 0, 0, false
}

// rawSSEUsageTap inspects SSE lines as they stream without buffering the response.
type rawSSEUsageTap struct {
	inner     io.ReadCloser
	lineBuf   bytes.Buffer
	inTokens  int
	outTokens int
	hasUsage  bool
	closed    bool
	onClose   func(inTok, outTok int, ok bool)
}

func newRawSSEUsageTap(inner io.ReadCloser, onClose func(inTok, outTok int, ok bool)) *rawSSEUsageTap {
	return &rawSSEUsageTap{inner: inner, onClose: onClose}
}

func (t *rawSSEUsageTap) Read(p []byte) (int, error) {
	n, err := t.inner.Read(p)
	if n > 0 {
		t.inspectBytes(p[:n])
	}
	if err == io.EOF {
		t.finish()
	}
	return n, err
}

func (t *rawSSEUsageTap) Close() error {
	t.finish()
	return t.inner.Close()
}

func (t *rawSSEUsageTap) finish() {
	if t.closed {
		return
	}
	t.closed = true
	if t.lineBuf.Len() > 0 {
		t.inspectLine(t.lineBuf.Bytes())
		t.lineBuf.Reset()
	}
	if t.onClose != nil {
		t.onClose(t.inTokens, t.outTokens, t.hasUsage)
	}
}

func (t *rawSSEUsageTap) inspectBytes(chunk []byte) {
	for _, b := range chunk {
		if b == '\n' {
			t.inspectLine(t.lineBuf.Bytes())
			t.lineBuf.Reset()
		} else if t.lineBuf.Len() < 64*1024 {
			t.lineBuf.WriteByte(b)
		}
	}
}

func (t *rawSSEUsageTap) inspectLine(line []byte) {
	trimmed := bytes.TrimSpace(line)
	if !bytes.HasPrefix(trimmed, []byte("data:")) {
		return
	}
	payload := bytes.TrimSpace(bytes.TrimPrefix(trimmed, []byte("data:")))
	if len(payload) == 0 || bytes.Equal(payload, []byte("[DONE]")) {
		return
	}
	if !bytes.Contains(payload, []byte(`"usage"`)) {
		return
	}
	inTok, outTok, ok := parseRawJSONUsage(payload)
	if ok {
		if inTok > t.inTokens {
			t.inTokens = inTok
		}
		if outTok > t.outTokens {
			t.outTokens = outTok
		}
		t.hasUsage = true
	}
}
