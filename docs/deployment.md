# BettaGate Deployment Guide

## Docker Compose
Deploy locally or in staging using Docker Compose:

```bash
docker-compose up -d
```

## Production Deployment
- **Database**: PostgreSQL 15+ instance with read-replicas.
- **Cache**: Redis 7+ cluster for rate limiting and quota counters.
- **Container Orchestration**: Kubernetes deployment with Horizontal Pod Autoscaler based on CPU & Request Latency.

## Observability (OpenTelemetry)

BettaGate exports OpenTelemetry traces via OTLP/HTTP when an endpoint is configured:

```bash
export BG_OTEL_EXPORTER_OTLP_ENDPOINT=http://jaeger:4318   # or OTEL_EXPORTER_OTLP_ENDPOINT
```

Span names: `gateway.chat_completions`, `gateway.embeddings` (request level) and
`provider_chat_execution`, `provider_embeddings_execution` (upstream level).
The W3C `traceparent` header is propagated to upstream providers automatically,
so traces span client → BettaGate → provider. Without an endpoint, tracing
falls back to log-only propagation (no exporter, no overhead).

## RBAC & Organization Scoping

SSO users default to `global_role=admin` (platform admin, full control-plane
access). To enable org-scoped isolation, set the default role for new SSO users
to `user`; they will only see/manage organizations listed in
`user_organizations` (backfilled to the default org by migration 000006):

```bash
export BG_SSO_DEFAULT_ROLE=user
```

## SSO Providers

Beyond GitHub, BettaGate supports Google and any generic OpenID Connect
provider (Okta, Keycloak, Azure AD, ...) with ID-token signature verification:

```bash
# Google
export BG_SSO_GOOGLE_CLIENT_ID=...
export BG_SSO_GOOGLE_CLIENT_SECRET=...

# Generic OIDC
export BG_SSO_OIDC_DISCOVERY_URL=https://idp.example.com/.well-known/openid-configuration
export BG_SSO_OIDC_CLIENT_ID=...
export BG_SSO_OIDC_CLIENT_SECRET=...
```

## Fine-Grained Quotas & Audit

- API keys and applications accept `monthly_budget_usd` (create/update). The
  data plane checks API-key → application → organization budgets in order;
  the first exceeded level returns `429 budget_exceeded`.
- Control-plane mutations (create/update/delete of providers, keys, routing
  rules, budgets, members, ...) are recorded in `admin_events` and readable by
  platform admins via `GET /api/v1/audit/events`.
- Routing rule changes are broadcast to all replicas via PostgreSQL
  LISTEN/NOTIFY (`bettagate_routing_changed`), so rule edits apply immediately
  without restarts.

## Media Endpoints

OpenAI-compatible media endpoints are proxied through the same gateway
pipeline (auth, routing, same-model failover, usage events):

- `POST /v1/images/generations` (DALL-E style image generation)
- `POST /v1/audio/speech` (TTS, returns audio bytes)
- `POST /v1/audio/transcriptions` (multipart `file` + `model` fields)

## Native Protocol Endpoints

Schemas are proxied transparently (no translation), only the model alias is
replaced with the resolved upstream id:

- `POST /v1/messages` and `POST /v1/messages/count_tokens` (Anthropic Messages API)
- `POST /v1/responses` (OpenAI Responses API)

Streaming responses are copied through as-is.

## Prompt Templates

Versioned prompt templates can be injected at request time (variables use
`{{name}}` placeholders; missing variables return an explicit error):

```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk-..." \
  -H "Content-Type: application/json" \
  -H "X-BettaGate-Prompt-ID: <prompt-id>" \
  -H 'X-BettaGate-Prompt-Variables: {"topic":"physics"}' \
  -d '{"model":"gpt-4o","messages":[{"role":"user","content":"explain it"}]}'
```

Manage prompts via `/api/v1/prompts` (create, list, get, update, delete) and
`/api/v1/prompts/{id}/versions` (list, add immutable version snapshots).

## Caching Layers

- **Exact-match cache** (enabled by `BG_CACHE_ENABLED=true`, no embedding
  needed): identical requests (org + model + messages fingerprint) are served
  from memory.
- **Semantic cache** (requires `BG_CACHE_EMBEDDING_MODEL/BASE_URL/API_KEY`):
  cosine-similarity layer checked after the exact cache.

Usage events mark `metadata.cache_type=exact|semantic` and the
`/api/v1/usage/timeseries` endpoint powers the 14-day usage/error dashboard.

## Data Retention & Compliance

Set `BG_RETENTION_DAYS` (e.g. `90`) to prune `usage_events` and `admin_events`
older than the window on a daily background job. See `docs/compliance.md` for
the SOC 2 / GDPR control mapping.

Provider health probe results are shared across replicas via Redis
(`bettagate:health:*`), so a probe failure observed by one instance routes
traffic away on all instances until the down-marker expires.

## Semantic Cache

The gateway can serve semantically similar requests from a response cache
(in-memory, or Redis-shared when `BG_REDIS_ADDR` is set). Only deterministic
(`temperature=0`/unset), non-streaming, tool-free, multimodal-free and PII-free
requests are cached. Enable it by configuring an OpenAI-compatible embedding
endpoint:

```bash
export BG_CACHE_ENABLED=true
export BG_CACHE_EMBEDDING_MODEL=text-embedding-3-small
export BG_CACHE_EMBEDDING_BASE_URL=https://api.openai.com/v1
export BG_CACHE_EMBEDDING_API_KEY=sk-...
export BG_CACHE_SIMILARITY_THRESHOLD=0.95
export BG_CACHE_TTL=24h
```

Cache hits emit `usage_available=true` usage events with
`metadata.cache_hit=true` and expose `gateway_cache_hits_total` /
`gateway_cache_misses_total` Prometheus metrics.

## Conditional Routing & Canary

Routing rule targets may declare `conditions` matched against request
attributes derived from `X-BettaGate-*` headers (lowercased). Example: a canary
rule for `gpt-4o` sends 10% of `tier=gold` traffic to the new model:

```json
{
  "match_model": "gpt-4o",
  "strategy": "canary",
  "targets": [
    { "provider_id": "stable", "model_id": "gpt-4o", "priority": 1, "weight": 90 },
    { "provider_id": "canary", "model_id": "gpt-4o-2026-08", "priority": 2, "weight": 10,
      "conditions": { "tier": "gold" } }
  ]
}
```

```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk-..." \
  -H "Content-Type: application/json" \
  -H "X-BettaGate-Tier: gold" \
  -d '{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}'
```
