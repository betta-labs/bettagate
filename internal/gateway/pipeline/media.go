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

// ExecuteImageGeneration runs same-model failover for /v1/images/generations.
func (p *DataPipeline) ExecuteImageGeneration(ctx context.Context, pCtx *PipelineContext, req *provider.ImageGenerationRequest) (*provider.ImageGenerationResponse, error) {
	start := time.Now()
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if req == nil || req.Model == "" {
		return nil, normalize.ErrMissingModel
	}
	if err := p.checkGovernance(pCtx, req.Model); err != nil {
		p.recordBlocked(pCtx, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}
	route, err := p.resolveRoute(ctx, pCtx, req.Model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	var lastErr error
	for _, target := range route.Targets {
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			continue
		}
		prov, lerr := p.lookupProvider(target.ProviderID, req.Model)
		if lerr != nil {
			lastErr = lerr
			continue
		}
		imgProv, ok := prov.(provider.ImageProvider)
		if !ok {
			continue
		}
		execReq := *req
		execReq.UpstreamModel = target.UpstreamModel
		resp, perr := imgProv.ImageGeneration(ctx, &execReq)
		if perr == nil {
			p.breakers.Get(target.ProviderID).RecordSuccess()
			p.metrics.RecordRequest(prov.Name(), req.Model, "200", "none")
			latencyMs := time.Since(start).Milliseconds()
			p.emitUsageEvent(&usage.UsageEvent{
				RequestID: pCtx.RequestID, OrgID: pCtx.OrgID, APIKeyID: pCtx.APIKeyID, AppID: pCtx.AppID, UserID: pCtx.UserID,
				ProviderID: &target.ProviderID, ModelID: &target.ModelID,
				UsageAvailable: false, LatencyMs: &latencyMs, Status: "success", Currency: "USD",
				Metadata: map[string]any{"media": "image"}, CreatedAt: time.Now(),
			})
			return resp, nil
		}
		status := routing.ExtractStatusCode(perr)
		p.breakers.Get(target.ProviderID).RecordFailure(status)
		p.metrics.RecordRequest(prov.Name(), req.Model, fmt.Sprintf("%d", status), "upstream_error")
		lastErr = perr
		if !routing.IsFailoverable(status) {
			p.emitErrorUsageEvent(pCtx, &target, req.Model, perr, time.Since(start).Milliseconds())
			return nil, perr
		}
	}
	return nil, p.mediaFail(pCtx, req.Model, lastErr, start)
}

// ExecuteSpeech runs same-model failover for /v1/audio/speech.
func (p *DataPipeline) ExecuteSpeech(ctx context.Context, pCtx *PipelineContext, req *provider.SpeechRequest) (*provider.SpeechResponse, error) {
	start := time.Now()
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if req == nil || req.Model == "" {
		return nil, normalize.ErrMissingModel
	}
	if err := p.checkGovernance(pCtx, req.Model); err != nil {
		p.recordBlocked(pCtx, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}
	route, err := p.resolveRoute(ctx, pCtx, req.Model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	var lastErr error
	for _, target := range route.Targets {
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			continue
		}
		prov, lerr := p.lookupProvider(target.ProviderID, req.Model)
		if lerr != nil {
			lastErr = lerr
			continue
		}
		audioProv, ok := prov.(provider.AudioProvider)
		if !ok {
			continue
		}
		execReq := *req
		execReq.UpstreamModel = target.UpstreamModel
		resp, perr := audioProv.Speech(ctx, &execReq)
		if perr == nil {
			p.breakers.Get(target.ProviderID).RecordSuccess()
			p.metrics.RecordRequest(prov.Name(), req.Model, "200", "none")
			latencyMs := time.Since(start).Milliseconds()
			p.emitUsageEvent(&usage.UsageEvent{
				RequestID: pCtx.RequestID, OrgID: pCtx.OrgID, APIKeyID: pCtx.APIKeyID, AppID: pCtx.AppID, UserID: pCtx.UserID,
				ProviderID: &target.ProviderID, ModelID: &target.ModelID,
				UsageAvailable: false, LatencyMs: &latencyMs, Status: "success", Currency: "USD",
				Metadata: map[string]any{"media": "speech"}, CreatedAt: time.Now(),
			})
			return resp, nil
		}
		status := routing.ExtractStatusCode(perr)
		p.breakers.Get(target.ProviderID).RecordFailure(status)
		p.metrics.RecordRequest(prov.Name(), req.Model, fmt.Sprintf("%d", status), "upstream_error")
		lastErr = perr
		if !routing.IsFailoverable(status) {
			p.emitErrorUsageEvent(pCtx, &target, req.Model, perr, time.Since(start).Milliseconds())
			return nil, perr
		}
	}
	return nil, p.mediaFail(pCtx, req.Model, lastErr, start)
}

// ExecuteTranscription runs same-model failover for /v1/audio/transcriptions.
func (p *DataPipeline) ExecuteTranscription(ctx context.Context, pCtx *PipelineContext, req *provider.AudioTranscriptionRequest) (*provider.AudioTranscriptionResponse, error) {
	start := time.Now()
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if req == nil || req.Model == "" {
		return nil, normalize.ErrMissingModel
	}
	if err := p.checkGovernance(pCtx, req.Model); err != nil {
		p.recordBlocked(pCtx, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}
	route, err := p.resolveRoute(ctx, pCtx, req.Model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	var lastErr error
	for _, target := range route.Targets {
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			continue
		}
		prov, lerr := p.lookupProvider(target.ProviderID, req.Model)
		if lerr != nil {
			lastErr = lerr
			continue
		}
		audioProv, ok := prov.(provider.AudioProvider)
		if !ok {
			continue
		}
		execReq := *req
		execReq.UpstreamModel = target.UpstreamModel
		resp, perr := audioProv.Transcription(ctx, &execReq)
		if perr == nil {
			p.breakers.Get(target.ProviderID).RecordSuccess()
			p.metrics.RecordRequest(prov.Name(), req.Model, "200", "none")
			latencyMs := time.Since(start).Milliseconds()
			p.emitUsageEvent(&usage.UsageEvent{
				RequestID: pCtx.RequestID, OrgID: pCtx.OrgID, APIKeyID: pCtx.APIKeyID, AppID: pCtx.AppID, UserID: pCtx.UserID,
				ProviderID: &target.ProviderID, ModelID: &target.ModelID,
				UsageAvailable: false, LatencyMs: &latencyMs, Status: "success", Currency: "USD",
				Metadata: map[string]any{"media": "transcription"}, CreatedAt: time.Now(),
			})
			return resp, nil
		}
		status := routing.ExtractStatusCode(perr)
		p.breakers.Get(target.ProviderID).RecordFailure(status)
		p.metrics.RecordRequest(prov.Name(), req.Model, fmt.Sprintf("%d", status), "upstream_error")
		lastErr = perr
		if !routing.IsFailoverable(status) {
			p.emitErrorUsageEvent(pCtx, &target, req.Model, perr, time.Since(start).Milliseconds())
			return nil, perr
		}
	}
	return nil, p.mediaFail(pCtx, req.Model, lastErr, start)
}

func (p *DataPipeline) mediaFail(pCtx *PipelineContext, model string, lastErr error, start time.Time) error {
	latencyMs := time.Since(start).Milliseconds()
	if lastErr != nil {
		p.emitErrorUsageEvent(pCtx, nil, model, lastErr, latencyMs)
		return lastErr
	}
	p.emitErrorUsageEvent(pCtx, nil, model, normalize.ErrNoHealthyUpstream, latencyMs)
	return normalize.NewGatewayError(http.StatusBadGateway, "api_error", "no_healthy_provider", "no healthy upstream provider targets available for model "+model, nil)
}
