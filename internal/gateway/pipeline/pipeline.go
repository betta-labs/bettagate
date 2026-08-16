package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/cache"
	domainPrompt "github.com/betta-labs/bettagate/internal/domain/prompt"
	"github.com/betta-labs/bettagate/internal/domain/usage"
	"github.com/betta-labs/bettagate/internal/gateway/guardrail"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/observability"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/routing"
	"github.com/betta-labs/bettagate/pkg/pii"
)

type ProviderLookupFunc func(providerID string) (provider.Provider, error)

// PriceLookupFunc resolves a model's per-1M-token prices so the pipeline can
// attach an honest estimated cost to UsageEvents. Returning ok=false leaves
// EstimatedCost unset (usage is still recorded, cost is simply unknown).
type PriceLookupFunc func(ctx context.Context, orgID, modelID string) (inputPrice, outputPrice float64, ok bool)

type DataPipeline struct {
	piiEngine        pii.Engine
	guardEngine      guardrail.Engine
	resolver         routing.Resolver
	providerLookup   ProviderLookupFunc
	priceLookup      PriceLookupFunc
	metrics          *observability.Metrics
	usageChan        chan *usage.UsageEvent
	breakers         *routing.CircuitBreakerRegistry
	cache            *cache.SemanticCache
	exactCache       *cache.ExactCache
	exactTTL         time.Duration
	healthStore      routing.HealthStateStore
	promptResolver   func(ctx context.Context, promptID string) (*domainPrompt.Prompt, error)
	wrrSelector      *routing.SmoothWeightedSelector
	canarySelector   *routing.CanaryWeightedSelector
	prioritySelector *routing.PrioritySelector
}

func NewDataPipeline(
	piiEngine pii.Engine,
	resolver routing.Resolver,
	providerLookup ProviderLookupFunc,
	metrics *observability.Metrics,
	usageChan chan *usage.UsageEvent,
	breakers *routing.CircuitBreakerRegistry,
	priceLookup PriceLookupFunc,
) *DataPipeline {
	if piiEngine == nil {
		piiEngine = pii.NewNativeEngine()
	}
	if metrics == nil {
		metrics = observability.DefaultMetrics()
	}
	if breakers == nil {
		breakers = routing.NewCircuitBreakerRegistry(routing.DefaultFailureThreshold, routing.DefaultCooldownDuration)
	}
	return &DataPipeline{
		piiEngine:        piiEngine,
		guardEngine:      guardrail.NewEngine(),
		resolver:         resolver,
		providerLookup:   providerLookup,
		metrics:          metrics,
		usageChan:        usageChan,
		breakers:         breakers,
		priceLookup:      priceLookup,
		wrrSelector:      routing.NewSmoothWeightedSelector(),
		canarySelector:   routing.NewCanaryWeightedSelector(),
		prioritySelector: &routing.PrioritySelector{},
	}
}

// sanitizeMessages applies guardrail evaluation and PII anonymization while
// preserving every message field (tool calls, tool_call_id, vision parts,
// reasoning content). One PII session per message keeps placeholders
// consistent across the message's Content view and its structured Parts.
func (p *DataPipeline) sanitizeMessages(ctx context.Context, msgs []provider.ChatMessage) ([]provider.ChatMessage, []*pii.Session, error) {
	out := make([]provider.ChatMessage, len(msgs))
	sessions := make([]*pii.Session, len(msgs))

	for i, msg := range msgs {
		// Derive a plain-text view from structured parts when callers only
		// populate Parts (mirrors the handler's parseMessageContent behavior),
		// so guardrail/PII always have text to operate on.
		if msg.Content == "" && len(msg.Parts) > 0 {
			var sb strings.Builder
			for _, p := range msg.Parts {
				if p.Type == "text" && p.Text != "" {
					if sb.Len() > 0 {
						sb.WriteString("\n")
					}
					sb.WriteString(p.Text)
				}
			}
			msg.Content = sb.String()
		}

		if p.guardEngine != nil {
			evalRes, err := p.guardEngine.Evaluate(ctx, msg.Content)
			if err == nil && evalRes != nil {
				if evalRes.Action == "block" {
					return nil, nil, normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "guardrail_blocked", evalRes.ViolationReason, nil)
				}
				if evalRes.Action == "sanitize" && evalRes.SanitizedText != "" {
					msg.Content = evalRes.SanitizedText
				}
			}
		}

		session := pii.NewSession()
		anonContent, err := p.piiEngine.AnonymizeInto(msg.Content, session)
		if err != nil {
			return nil, nil, fmt.Errorf("pipeline: pii anonymization failed: %w", err)
		}

		// Anonymize structured text parts with the same session so upstream
		// responses echoing any part's placeholder can be restored.
		if len(msg.Parts) > 0 {
			for j := range msg.Parts {
				if msg.Parts[j].Type == "text" && msg.Parts[j].Text != "" {
					anonPart, partErr := p.piiEngine.AnonymizeInto(msg.Parts[j].Text, session)
					if partErr != nil {
						return nil, nil, fmt.Errorf("pipeline: pii anonymization of content part failed: %w", partErr)
					}
					msg.Parts[j].Text = anonPart
				}
			}
		}

		msg.Content = anonContent
		out[i] = msg
		sessions[i] = session
	}

	return out, sessions, nil
}

// estimateCost computes a usage cost estimate for a model, returning nil when
// no price lookup is configured or the model has no registered prices.
func (p *DataPipeline) estimateCost(ctx context.Context, orgID, modelID string, promptTokens, completionTokens int) *float64 {
	if p.priceLookup == nil || modelID == "" {
		return nil
	}
	inputPrice, outputPrice, ok := p.priceLookup(ctx, orgID, modelID)
	if !ok {
		return nil
	}
	cost := usage.CalculateCost(promptTokens, completionTokens, inputPrice, outputPrice)
	return &cost
}

func (p *DataPipeline) getOrderedTargets(route *routing.ResolvedRoute) []routing.RouteTarget {
	if len(route.Targets) <= 1 {
		return route.Targets
	}
	if route.Strategy == "canary" {
		primary, err := p.canarySelector.SelectTarget(route.Targets, p.breakers)
		if err == nil && primary != nil {
			ordered := []routing.RouteTarget{*primary}
			for _, t := range route.Targets {
				if t.ProviderID != primary.ProviderID || t.ModelID != primary.ModelID {
					ordered = append(ordered, t)
				}
			}
			return ordered
		}
	}
	if route.Strategy == "weighted" || route.Strategy == "round_robin" {
		primary, err := p.wrrSelector.SelectTarget(route.Targets, p.breakers)
		if err == nil && primary != nil {
			ordered := []routing.RouteTarget{*primary}
			for _, t := range route.Targets {
				if t.ProviderID != primary.ProviderID || t.ModelID != primary.ModelID {
					ordered = append(ordered, t)
				}
			}
			return ordered
		}
	}
	return route.Targets
}

// isClientGone reports whether the request context was canceled by the caller
// (browser disconnect, gateway shutdown) rather than an upstream failure.
// Client disconnects must not trip the circuit breaker or burn retries.
func isClientGone(ctx context.Context, err error) bool {
	return errors.Is(err, context.Canceled) || ctx.Err() == context.Canceled
}

func (p *DataPipeline) GuardEngine() guardrail.Engine {
	return p.guardEngine
}

func (p *DataPipeline) Breakers() *routing.CircuitBreakerRegistry {
	return p.breakers
}

// SetCache attaches the semantic response cache. The cache is a best-effort
// optimization: failures disable it per request without failing the call.
func (p *DataPipeline) SetCache(c *cache.SemanticCache) {
	p.cache = c
}

// SetExactCache enables the deterministic exact-match cache (checked before
// the semantic cache; no embedding cost).
func (p *DataPipeline) SetExactCache(c *cache.ExactCache, ttl time.Duration) {
	p.exactCache = c
	p.exactTTL = ttl
}

// SetHealthStore enables shared provider-health filtering across replicas.
func (p *DataPipeline) SetHealthStore(store routing.HealthStateStore) {
	p.healthStore = store
}

// SetPromptResolver enables prompt template injection via the
// X-BettaGate-Prompt-ID header (rendered with X-BettaGate-Prompt-Variables).
func (p *DataPipeline) SetPromptResolver(resolver func(ctx context.Context, promptID string) (*domainPrompt.Prompt, error)) {
	p.promptResolver = resolver
}

// cacheModelKey scopes cached responses to (organization, client model) so
// different orgs with different providers never share responses.
func (p *DataPipeline) cacheModelKey(orgID, model string) string {
	return orgID + "|" + model
}

// cacheable reports whether a request may be served from / stored into the
// semantic cache. Only deterministic, non-streaming, tool-free, PII-free
// single-answer requests are cached; everything else bypasses the cache.
func (p *DataPipeline) cacheable(req *provider.ChatRequest, sessions []*pii.Session) bool {
	if req == nil || req.Stream {
		return false
	}
	if req.N != nil && *req.N > 1 {
		return false
	}
	if len(req.Tools) > 0 || req.ToolChoice != nil {
		return false
	}
	if req.Temperature != nil && *req.Temperature != 0 {
		return false
	}
	if len(req.Messages) == 0 {
		return false
	}
	for _, m := range req.Messages {
		if len(m.Parts) > 0 {
			return false // multimodal content skipped
		}
	}
	for _, s := range sessions {
		if s != nil && len(s.Forward) > 0 {
			return false // PII present: never cache
		}
	}
	return true
}

// cacheText returns the anonymized text used as the embedding input (the last
// non-empty user message).
func (p *DataPipeline) cacheText(msgs []provider.ChatMessage) (string, bool) {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "user" && strings.TrimSpace(msgs[i].Content) != "" {
			return msgs[i].Content, true
		}
	}
	return "", false
}

// exactCacheKey fingerprints (org, model, anonymized messages) for the
// deterministic cache.
func (p *DataPipeline) exactCacheKey(orgID, model string, msgs []provider.ChatMessage) string {
	raw, _ := json.Marshal(msgs)
	sum := sha256.Sum256([]byte(orgID + "|" + model + "|" + string(raw)))
	return hex.EncodeToString(sum[:])
}

// injectPrompt prepends a rendered prompt template as a system message when
// the request metadata references one. The original request is not mutated.
func (p *DataPipeline) injectPrompt(ctx context.Context, pCtx *PipelineContext, msgs []provider.ChatMessage) ([]provider.ChatMessage, error) {
	if p.promptResolver == nil || pCtx == nil {
		return msgs, nil
	}
	promptID := pCtx.Metadata["prompt"]
	if promptID == "" {
		return msgs, nil
	}
	prompt, err := p.promptResolver(ctx, promptID)
	if err != nil || prompt == nil {
		return nil, fmt.Errorf("prompt %q not found", promptID)
	}
	vars := map[string]string{}
	if raw := pCtx.Metadata["prompt_variables"]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &vars); err != nil {
			return nil, fmt.Errorf("invalid prompt variables JSON: %w", err)
		}
	}
	rendered, err := domainPrompt.Render(prompt.Template, vars)
	if err != nil {
		return nil, err
	}
	out := make([]provider.ChatMessage, 0, len(msgs)+1)
	out = append(out, provider.ChatMessage{Role: "system", Content: rendered})
	return append(out, msgs...), nil
}

type PipelineContext struct {
	OrgID     string
	AppID     *string
	APIKeyID  *string
	RequestID string
	// Metadata carries request attributes (e.g. tier/canary from
	// X-BettaGate-* headers) used by conditional routing.
	Metadata map[string]string
}

// resolveRoute performs route resolution (Step 3) shared between stream and non-stream paths.
func (p *DataPipeline) resolveRoute(ctx context.Context, pCtx *PipelineContext, model string) (*routing.ResolvedRoute, error) {
	if p.resolver == nil {
		return nil, normalize.ErrModelNotFound
	}
	rctx, _ := observability.StartSpan(ctx, "gateway.route_resolution")
	route, err := p.resolver.ResolveWithMetadata(rctx, pCtx.OrgID, model, pCtx.Metadata)
	if err != nil {
		observability.EndSpanWithError(rctx, err)
		p.metrics.RecordRequest("unknown", model, "404", "model_not_found")
		return nil, err
	}
	observability.SetSpanAttribute(rctx, "strategy", string(route.Strategy))
	observability.SetSpanAttribute(rctx, "targets", len(route.Targets))
	observability.EndSpan(rctx)
	if len(route.Targets) == 0 {
		p.metrics.RecordRequest("unknown", model, "502", "no_healthy_upstream")
		return nil, normalize.ErrNoHealthyUpstream
	}
	return route, nil
}

// lookupProvider performs provider lookup (Step 4) shared between stream and non-stream paths.
func (p *DataPipeline) lookupProvider(providerID string, model string) (provider.Provider, error) {
	if p.providerLookup == nil {
		return nil, fmt.Errorf("pipeline: no provider lookup configured")
	}
	if p.healthStore != nil && p.healthStore.IsProviderHealthDown(providerID) {
		p.metrics.RecordRequest(providerID, model, "503", "provider_unhealthy")
		return nil, normalize.ErrNoHealthyUpstream.WithCause(fmt.Errorf("provider %q health status is unhealthy/down", providerID))
	}
	prov, err := p.providerLookup(providerID)
	if err != nil || prov == nil {
		p.metrics.RecordRequest(providerID, model, "502", "provider_not_found")
		return nil, normalize.ErrNoHealthyUpstream.WithCause(fmt.Errorf("provider %q not found in database: %v", providerID, err))
	}
	return prov, nil
}

// ExecuteChat runs the 7-step non-streaming pipeline with exponential retries and same-model failover.
func (p *DataPipeline) ExecuteChat(
	ctx context.Context,
	pCtx *PipelineContext,
	req *provider.ChatRequest,
) (*provider.ChatResponse, error) {
	start := time.Now()

	// Step 1: Validation
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if req == nil || req.Model == "" {
		return nil, normalize.ErrMissingModel
	}

	msgs, pErr := p.injectPrompt(ctx, pCtx, req.Messages)
	if pErr != nil {
		gwErr := normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "prompt_render_failed", pErr.Error(), nil)
		p.emitErrorUsageEvent(pCtx, nil, req.Model, gwErr, time.Since(start).Milliseconds())
		return nil, gwErr
	}

	p.metrics.IncActiveRequests("gateway", req.Model)
	defer p.metrics.DecActiveRequests("gateway", req.Model)

	// Step 2: Guardrail & PII Validation (preserves tool calls / parts / reasoning)
	gctx, _ := observability.StartSpan(ctx, "gateway.guardrail")
	anonymizedMsgs, piiSessions, gErr := p.sanitizeMessages(gctx, msgs)
	if gErr != nil {
		observability.EndSpanWithError(gctx, gErr)
		p.emitErrorUsageEvent(pCtx, nil, req.Model, gErr, time.Since(start).Milliseconds())
		return nil, gErr
	}
	observability.SetSpanAttribute(gctx, "messages", len(msgs))
	observability.EndSpan(gctx)

	baseReq := *req
	baseReq.Messages = anonymizedMsgs

	// Step 3: Route Resolution
	route, err := p.resolveRoute(ctx, pCtx, req.Model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	// Trace span
	ctx, _ = observability.StartSpan(ctx, "provider_chat_execution")
	defer observability.EndSpan(ctx)

	var lastErr error

	// Step 3b: Cache lookup (exact-match first, then semantic).
	var cacheQ *cache.Query
	exactKey := ""
	if p.cache != nil || p.exactCache != nil {
		if _, ok := p.cacheText(baseReq.Messages); ok && p.cacheable(req, piiSessions) {
			if p.exactCache != nil {
				exactKey = p.exactCacheKey(pCtx.OrgID, req.Model, baseReq.Messages)
				if payload, hit := p.exactCache.Get(exactKey); hit {
					var cached provider.ChatResponse
					if err := json.Unmarshal(payload, &cached); err == nil && len(cached.Choices) > 0 {
						return p.serveCachedResponse(ctx, pCtx, route, &cached, "exact", start), nil
					}
				}
			}
			if p.cache != nil {
				text, _ := p.cacheText(baseReq.Messages)
				cacheQ = p.cache.Begin(ctx, text)
				if payload, hit, cErr := cacheQ.Get(p.cacheModelKey(pCtx.OrgID, req.Model)); cErr == nil && hit {
					var cached provider.ChatResponse
					if err := json.Unmarshal(payload, &cached); err == nil && len(cached.Choices) > 0 {
						return p.serveCachedResponse(ctx, pCtx, route, &cached, "semantic", start), nil
					}
				}
			}
		}
	}

	// Step 4 & 5: Failover loop across ordered targets (Model Capability Is Sacred — same model only)
	for targetIdx, target := range p.getOrderedTargets(route) {
		// Check circuit breaker
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			observability.AddSpanEvent(ctx, "circuit_breaker_open", map[string]string{"provider": target.ProviderID})
			lastErr = normalize.ErrNoHealthyUpstream.WithCause(fmt.Errorf("circuit breaker for provider %q is OPEN (cooling down)", target.ProviderID))
			continue
		}

		prov, err := p.lookupProvider(target.ProviderID, req.Model)
		if err != nil {
			p.breakers.Get(target.ProviderID).RecordFailure(502)
			lastErr = err
			continue
		}

		execReq := baseReq
		execReq.UpstreamModel = target.UpstreamModel

		// Local retry loop on same target for transient errors
		maxRetries := routing.DefaultMaxRetries
		for attempt := 0; attempt <= maxRetries; attempt++ {
			resp, chatErr := prov.Chat(ctx, &execReq)
			latencyMs := time.Since(start).Milliseconds()

			if chatErr == nil {
				// Success! Record circuit success
				p.breakers.Get(target.ProviderID).RecordSuccess()
				observability.SetSpanAttribute(ctx, "provider", prov.Name())
				observability.SetSpanAttribute(ctx, "prompt_tokens", resp.Usage.PromptTokens)
				observability.SetSpanAttribute(ctx, "completion_tokens", resp.Usage.CompletionTokens)

				// Store the response in the semantic cache (best-effort).
				if cacheQ != nil {
					p.metrics.RecordCacheMiss(req.Model)
					if payload, mErr := json.Marshal(resp); mErr == nil {
						_ = cacheQ.Put(p.cacheModelKey(pCtx.OrgID, req.Model), payload)
					}
				}
				if exactKey != "" && p.exactCache != nil {
					if payload, mErr := json.Marshal(resp); mErr == nil {
						p.exactCache.Put(exactKey, payload, p.exactTTL)
					}
				}

				// Step 5b: Metrics
				p.metrics.RecordRequest(prov.Name(), req.Model, "200", "none")
				p.metrics.ObserveLatency(prov.Name(), req.Model, "200", float64(latencyMs))
				p.metrics.AddTokens(prov.Name(), req.Model, "prompt", uint64(resp.Usage.PromptTokens))
				p.metrics.AddTokens(prov.Name(), req.Model, "completion", uint64(resp.Usage.CompletionTokens))

				// Step 6: PII Deanonymization
				for i := range resp.Choices {
					resp.Choices[i].Message.Content = p.deanonymizeText(resp.Choices[i].Message.Content, piiSessions)
				}

				// Step 7: Async Usage Event
				p.emitUsageEvent(&usage.UsageEvent{
					RequestID:      pCtx.RequestID,
					OrgID:          pCtx.OrgID,
					APIKeyID:       pCtx.APIKeyID,
					AppID:          pCtx.AppID,
					ProviderID:     &target.ProviderID,
					ModelID:        &target.ModelID,
					InputTokens:    resp.Usage.PromptTokens,
					OutputTokens:   resp.Usage.CompletionTokens,
					TotalTokens:    resp.Usage.TotalTokens,
					UsageAvailable: true,
					EstimatedCost:  p.estimateCost(ctx, pCtx.OrgID, target.ModelID, resp.Usage.PromptTokens, resp.Usage.CompletionTokens),
					LatencyMs:      &latencyMs,
					Status:         "success",
					Currency:       "USD",
					CreatedAt:      time.Now(),
				})

				return resp, nil
			}

			// Outbound call failed
			statusCode := routing.ExtractStatusCode(chatErr)
			if isClientGone(ctx, chatErr) {
				p.emitErrorUsageEvent(pCtx, &target, req.Model, chatErr, time.Since(start).Milliseconds())
				return nil, chatErr
			}
			p.breakers.Get(target.ProviderID).RecordFailure(statusCode)
			p.metrics.RecordRequest(prov.Name(), req.Model, fmt.Sprintf("%d", statusCode), "upstream_error")
			lastErr = chatErr
			observability.AddSpanEvent(ctx, "failover_triggered", map[string]string{
				"provider": target.ProviderID, "status": fmt.Sprintf("%d", statusCode),
			})

			// If error is permanent (400, 403, 404, 413), DO NOT retry or failover — return immediately
			if !routing.IsFailoverable(statusCode) {
				p.emitErrorUsageEvent(pCtx, &target, req.Model, chatErr, time.Since(start).Milliseconds())
				return nil, chatErr
			}

			// If transient & retry attempts remaining, sleep backoff and retry same target
			if routing.IsRetryable(statusCode) && attempt < maxRetries {
				delay := routing.BackoffDelay(attempt, "")
				select {
				case <-time.After(delay):
				case <-ctx.Done():
					return nil, ctx.Err()
				}
				continue
			}

			// Exhausted retries for this target — break inner attempt loop and failover to next target
			break
		}

		_ = targetIdx
	}

	if lastErr != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, lastErr, time.Since(start).Milliseconds())
		return nil, lastErr
	}
	p.emitErrorUsageEvent(pCtx, nil, req.Model, normalize.ErrNoHealthyUpstream, time.Since(start).Milliseconds())
	return nil, normalize.ErrNoHealthyUpstream
}

// ExecuteChatStream runs the pipeline for streaming requests with same-model failover before the first SSE chunk.
func (p *DataPipeline) ExecuteChatStream(
	ctx context.Context,
	pCtx *PipelineContext,
	req *provider.ChatRequest,
) (<-chan provider.StreamEvent, error) {
	start := time.Now()

	// Step 1: Validation
	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if req == nil || req.Model == "" {
		return nil, normalize.ErrMissingModel
	}

	msgs, pErr := p.injectPrompt(ctx, pCtx, req.Messages)
	if pErr != nil {
		gwErr := normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "prompt_render_failed", pErr.Error(), nil)
		p.emitErrorUsageEvent(pCtx, nil, req.Model, gwErr, time.Since(start).Milliseconds())
		return nil, gwErr
	}

	// Step 2: Guardrail & PII Validation (streaming path — same protection as non-streaming)
	gctx, _ := observability.StartSpan(ctx, "gateway.guardrail")
	anonymizedMsgs, piiSessions, gErr := p.sanitizeMessages(gctx, msgs)
	if gErr != nil {
		observability.EndSpanWithError(gctx, gErr)
		p.emitErrorUsageEvent(pCtx, nil, req.Model, gErr, time.Since(start).Milliseconds())
		return nil, gErr
	}
	observability.SetSpanAttribute(gctx, "messages", len(msgs))
	observability.EndSpan(gctx)

	baseReq := *req
	baseReq.Messages = anonymizedMsgs
	baseReq.Stream = true

	// Step 3: Route Resolution
	route, err := p.resolveRoute(ctx, pCtx, req.Model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	ctx, _ = observability.StartSpan(ctx, "provider_chat_stream_execution")
	defer observability.EndSpan(ctx)

	var upstreamCh <-chan provider.StreamEvent
	var activeTarget *routing.RouteTarget
	var activeProv provider.Provider
	var lastErr error

	// Try targets until stream connection is successfully established
	for _, target := range p.getOrderedTargets(route) {
		if !p.breakers.Get(target.ProviderID).IsAvailable() {
			observability.AddSpanEvent(ctx, "circuit_breaker_open", map[string]string{"provider": target.ProviderID})
			continue
		}

		prov, err := p.lookupProvider(target.ProviderID, req.Model)
		if err != nil {
			p.breakers.Get(target.ProviderID).RecordFailure(502)
			lastErr = err
			continue
		}

		execReq := baseReq
		execReq.UpstreamModel = target.UpstreamModel

		p.metrics.IncActiveRequests("gateway", req.Model)

		ch, streamErr := prov.ChatStream(ctx, &execReq)
		if streamErr != nil {
			p.metrics.DecActiveRequests("gateway", req.Model)
			statusCode := routing.ExtractStatusCode(streamErr)
			if isClientGone(ctx, streamErr) {
				lastErr = streamErr
				break
			}
			p.breakers.Get(target.ProviderID).RecordFailure(statusCode)
			p.metrics.RecordRequest(prov.Name(), req.Model, fmt.Sprintf("%d", statusCode), "upstream_error")
			lastErr = streamErr
			observability.AddSpanEvent(ctx, "failover_triggered", map[string]string{
				"provider": target.ProviderID, "status": fmt.Sprintf("%d", statusCode),
			})

			if !routing.IsFailoverable(statusCode) {
				p.emitErrorUsageEvent(pCtx, &target, req.Model, streamErr, time.Since(start).Milliseconds())
				return nil, streamErr
			}
			continue
		}

		// Stream opened successfully!
		p.breakers.Get(target.ProviderID).RecordSuccess()
		upstreamCh = ch
		targetCopy := target
		activeTarget = &targetCopy
		activeProv = prov
		observability.SetSpanAttribute(ctx, "provider", prov.Name())
		break
	}

	if upstreamCh == nil {
		if lastErr != nil {
			p.emitErrorUsageEvent(pCtx, nil, req.Model, lastErr, time.Since(start).Milliseconds())
			return nil, lastErr
		}
		p.emitErrorUsageEvent(pCtx, nil, req.Model, normalize.ErrNoHealthyUpstream, time.Since(start).Milliseconds())
		return nil, normalize.ErrNoHealthyUpstream
	}

	outCh := make(chan provider.StreamEvent, 128)

	go func() {
		defer close(outCh)
		defer p.metrics.DecActiveRequests("gateway", req.Model)

		var finalUsage *provider.Usage
		var streamErr error

		for ev := range upstreamCh {
			if ev.Usage != nil {
				finalUsage = ev.Usage
			}
			if ev.Err != nil {
				streamErr = ev.Err
			}

			// Step 6: PII deanonymization on streamed content chunks
			if ev.Content != "" && ev.Err == nil {
				ev.Content = p.deanonymizeText(ev.Content, piiSessions)
			}

			select {
			case outCh <- ev:
			case <-ctx.Done():
				return
			}
		}

		// Stream completed — record metrics and emit usage event asynchronously
		latencyMs := time.Since(start).Milliseconds()
		if streamErr != nil {
			p.metrics.RecordRequest(activeProv.Name(), req.Model, "502", "stream_error")
			p.emitErrorUsageEvent(pCtx, activeTarget, req.Model, streamErr, latencyMs)
			return
		}

		p.metrics.RecordRequest(activeProv.Name(), req.Model, "200", "none")
		p.metrics.ObserveLatency(activeProv.Name(), req.Model, "200", float64(latencyMs))

		if finalUsage != nil {
			observability.SetSpanAttribute(ctx, "prompt_tokens", finalUsage.PromptTokens)
			observability.SetSpanAttribute(ctx, "completion_tokens", finalUsage.CompletionTokens)
			p.metrics.AddTokens(activeProv.Name(), req.Model, "prompt", uint64(finalUsage.PromptTokens))
			p.metrics.AddTokens(activeProv.Name(), req.Model, "completion", uint64(finalUsage.CompletionTokens))
			p.emitUsageEvent(&usage.UsageEvent{
				RequestID:      pCtx.RequestID,
				OrgID:          pCtx.OrgID,
				APIKeyID:       pCtx.APIKeyID,
				AppID:          pCtx.AppID,
				ProviderID:     &activeTarget.ProviderID,
				ModelID:        &activeTarget.ModelID,
				InputTokens:    finalUsage.PromptTokens,
				OutputTokens:   finalUsage.CompletionTokens,
				TotalTokens:    finalUsage.TotalTokens,
				UsageAvailable: true,
				EstimatedCost:  p.estimateCost(ctx, pCtx.OrgID, activeTarget.ModelID, finalUsage.PromptTokens, finalUsage.CompletionTokens),
				LatencyMs:      &latencyMs,
				Status:         "success",
				Currency:       "USD",
				CreatedAt:      time.Now(),
			})
		} else {
			p.emitUsageEvent(&usage.UsageEvent{
				RequestID:      pCtx.RequestID,
				OrgID:          pCtx.OrgID,
				APIKeyID:       pCtx.APIKeyID,
				AppID:          pCtx.AppID,
				ProviderID:     &activeTarget.ProviderID,
				ModelID:        &activeTarget.ModelID,
				UsageAvailable: false,
				LatencyMs:      &latencyMs,
				Status:         "success",
				Currency:       "USD",
				CreatedAt:      time.Now(),
			})
		}
	}()

	return outCh, nil
}

func (p *DataPipeline) emitUsageEvent(evt *usage.UsageEvent) {
	if p.usageChan != nil && evt != nil {
		select {
		case p.usageChan <- evt:
		default:
			// Non-blocking drop if channel buffer is full
		}
	}
}

// ExecuteEmbeddings runs the 7-step embeddings pipeline with Same-Model Failover.
func (p *DataPipeline) ExecuteEmbeddings(
	ctx context.Context,
	pCtx *PipelineContext,
	req *provider.EmbeddingRequest,
) (*provider.EmbeddingResponse, error) {
	start := time.Now()

	if pCtx == nil || pCtx.OrgID == "" {
		return nil, normalize.ErrInvalidAPIKey
	}
	if req == nil || req.Model == "" || len(req.Input) == 0 {
		return nil, normalize.ErrMissingModel
	}

	p.metrics.IncActiveRequests("gateway", req.Model)
	defer p.metrics.DecActiveRequests("gateway", req.Model)

	route, err := p.resolveRoute(ctx, pCtx, req.Model)
	if err != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, err, time.Since(start).Milliseconds())
		return nil, err
	}

	ctx, _ = observability.StartSpan(ctx, "provider_embeddings_execution")
	defer observability.EndSpan(ctx)

	var lastErr error

	for _, target := range route.Targets {
		cb := p.breakers.Get(target.ProviderID)
		if !cb.IsAvailable() {
			observability.AddSpanEvent(ctx, "circuit_breaker_open", map[string]string{"provider": target.ProviderID})
			continue
		}

		prov, err := p.lookupProvider(target.ProviderID, req.Model)
		if err != nil {
			cb.RecordFailure(502)
			lastErr = err
			continue
		}

		execReq := *req
		execReq.UpstreamModel = target.UpstreamModel
		if execReq.UpstreamModel == "" {
			execReq.UpstreamModel = target.ModelID
		}

		maxRetries := routing.DefaultMaxRetries
		for attempt := 0; attempt <= maxRetries; attempt++ {
			resp, embErr := prov.Embeddings(ctx, &execReq)
			latencyMs := time.Since(start).Milliseconds()

			if embErr == nil {
				cb.RecordSuccess()
				observability.SetSpanAttribute(ctx, "provider", prov.Name())
				observability.SetSpanAttribute(ctx, "prompt_tokens", resp.Usage.PromptTokens)

				p.metrics.RecordRequest(prov.Name(), req.Model, "200", "none")
				p.metrics.ObserveLatency(prov.Name(), req.Model, "200", float64(latencyMs))
				p.metrics.AddTokens(prov.Name(), req.Model, "prompt", uint64(resp.Usage.PromptTokens))

				latMs := latencyMs
				p.emitUsageEvent(&usage.UsageEvent{
					RequestID:      pCtx.RequestID,
					OrgID:          pCtx.OrgID,
					APIKeyID:       pCtx.APIKeyID,
					AppID:          pCtx.AppID,
					ProviderID:     &target.ProviderID,
					ModelID:        &target.ModelID,
					InputTokens:    resp.Usage.PromptTokens,
					OutputTokens:   0,
					TotalTokens:    resp.Usage.PromptTokens,
					UsageAvailable: true,
					EstimatedCost:  p.estimateCost(ctx, pCtx.OrgID, target.ModelID, resp.Usage.PromptTokens, 0),
					LatencyMs:      &latMs,
					Status:         "success",
					Currency:       "USD",
					CreatedAt:      time.Now(),
				})

				resp.Model = req.Model
				return resp, nil
			}

			lastErr = embErr
			statusCode := routing.ExtractStatusCode(embErr)
			if isClientGone(ctx, embErr) {
				break
			}
			cb.RecordFailure(statusCode)
			observability.AddSpanEvent(ctx, "failover_triggered", map[string]string{
				"provider": target.ProviderID, "status": fmt.Sprintf("%d", statusCode),
			})

			if !routing.IsRetryable(statusCode) || attempt == maxRetries {
				break
			}
			time.Sleep(routing.BackoffDelay(attempt, ""))
		}
	}

	if lastErr != nil {
		p.emitErrorUsageEvent(pCtx, nil, req.Model, lastErr, time.Since(start).Milliseconds())
		return nil, lastErr
	}

	p.emitErrorUsageEvent(pCtx, nil, req.Model, normalize.ErrNoHealthyUpstream, time.Since(start).Milliseconds())
	return nil, normalize.NewGatewayError(http.StatusBadGateway, "api_error", "no_healthy_provider", "no healthy upstream provider targets available for model "+req.Model, nil)
}

func (p *DataPipeline) deanonymizeText(text string, sessions []*pii.Session) string {
	if text == "" {
		return text
	}
	restored := text
	for _, session := range sessions {
		if session == nil {
			continue
		}
		if out, err := p.piiEngine.Deanonymize(restored, session); err == nil {
			restored = out
		}
	}
	return restored
}

// emitErrorUsageEvent records a failed request as a UsageEvent so the request
// audit trail includes errors (status="error", error_code, latency). Token
// counts are left zero and usage_available=false — we never invent usage for
// failed calls.
func (p *DataPipeline) emitErrorUsageEvent(pCtx *PipelineContext, target *routing.RouteTarget, model string, err error, latencyMs int64) {
	if pCtx == nil || pCtx.OrgID == "" {
		return
	}
	code := ""
	var gwErr *normalize.GatewayError
	if asErr, ok := err.(*normalize.GatewayError); ok {
		gwErr = asErr
	}
	if gwErr != nil {
		code = gwErr.Code
	}
	errorCode := code
	evt := &usage.UsageEvent{
		RequestID:      pCtx.RequestID,
		OrgID:          pCtx.OrgID,
		APIKeyID:       pCtx.APIKeyID,
		AppID:          pCtx.AppID,
		UsageAvailable: false,
		ErrorCode:      &errorCode,
		LatencyMs:      &latencyMs,
		Status:         "error",
		Currency:       "USD",
		CreatedAt:      time.Now(),
	}
	if target != nil {
		evt.ProviderID = &target.ProviderID
		evt.ModelID = &target.ModelID
	} else if model != "" {
		// No target resolved (retries exhausted / no healthy upstream): still
		// record the requested model so the ledger stays explainable.
		evt.ModelID = &model
	}
	p.emitUsageEvent(evt)
}

// serveCachedResponse emits the cache-hit usage event and returns the cached
// response (cache_type: "exact" or "semantic").
func (p *DataPipeline) serveCachedResponse(ctx context.Context, pCtx *PipelineContext, route *routing.ResolvedRoute, cached *provider.ChatResponse, cacheType string, start time.Time) *provider.ChatResponse {
	p.metrics.RecordCacheHit(cached.Model)
	latencyMs := time.Since(start).Milliseconds()
	target := route.Targets[0]
	p.emitUsageEvent(&usage.UsageEvent{
		RequestID:      pCtx.RequestID,
		OrgID:          pCtx.OrgID,
		APIKeyID:       pCtx.APIKeyID,
		AppID:          pCtx.AppID,
		ProviderID:     &target.ProviderID,
		ModelID:        &target.ModelID,
		InputTokens:    cached.Usage.PromptTokens,
		OutputTokens:   cached.Usage.CompletionTokens,
		TotalTokens:    cached.Usage.TotalTokens,
		UsageAvailable: true,
		EstimatedCost:  p.estimateCost(ctx, pCtx.OrgID, target.ModelID, cached.Usage.PromptTokens, cached.Usage.CompletionTokens),
		LatencyMs:      &latencyMs,
		Status:         "success",
		Currency:       "USD",
		Metadata:       map[string]any{"cache_hit": true, "cache_type": cacheType, "cache_tokens": cached.Usage.TotalTokens},
		CreatedAt:      time.Now(),
	})
	return cached
}
