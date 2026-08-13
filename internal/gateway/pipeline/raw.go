package pipeline

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/betta-labs/bettagate/internal/domain/usage"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/routing"
)

// RawCall invokes a provider's native protocol method for a resolved target.
type RawCall func(prov provider.Provider, upstreamModel string) (*provider.RawResponse, error)

// ExecuteRaw routes a native protocol request (Anthropic Messages, OpenAI
// Responses) through the pipeline: route resolution, same-model failover,
// circuit breaker, metrics and usage events. The body is proxied unchanged
// apart from the model alias rewrite done inside the adapter.
func (p *DataPipeline) ExecuteRaw(ctx context.Context, pCtx *PipelineContext, model, kind string, call RawCall) (*provider.RawResponse, error) {
	start := time.Now()
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if model == "" {
		return nil, normalize.ErrMissingModel
	}
	route, err := p.resolveRoute(ctx, pCtx, model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	var lastErr error
	for _, target := range route.Targets {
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
			latencyMs := time.Since(start).Milliseconds()
			p.emitUsageEvent(&usage.UsageEvent{
				RequestID: pCtx.RequestID, OrgID: pCtx.OrgID, APIKeyID: pCtx.APIKeyID, AppID: pCtx.AppID,
				ProviderID: &target.ProviderID, ModelID: &target.ModelID,
				UsageAvailable: false, LatencyMs: &latencyMs, Status: "success", Currency: "USD",
				Metadata: map[string]any{"protocol": kind}, CreatedAt: time.Now(),
			})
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
