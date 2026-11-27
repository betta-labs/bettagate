# BettaGate Architecture & System Design

## 1. System Overview

BettaGate follows a **Modular Monolith** pattern, isolating concerns between the Data Plane (Gateway Proxy on `:8080`) and Control Plane (Admin REST Server on `:8081` + Next.js Web Console on `:3000`).

```text
                  ┌──────────────────────────────────────┐
                  │      Enterprise Web Console          │
                  │    (Next.js 16 — Paper & Ink UI)     │
                  └──────────────────┬───────────────────┘
                                     │ :8081 Admin REST API
                  ┌──────────────────▼───────────────────┐
                  │        BettaGate Gateway Core        │
                  │   Unified Plugin Pipeline · Routing  │
                  │   Governance · PII · Telemetry (Go)  │
                  └─────────┬──────────────────┬─────────┘
                            │                  │
                PostgreSQL + Redis             ▼
                 (pgx / Shared State)     AI Providers
                             (OpenAI / Anthropic / Gemini / Bedrock /
                              VertexAI / Azure / DeepSeek / Compatible)
```

---

## 2. Unified Data Plane Execution Spine

All gateway endpoints (`/v1/chat/completions`, `/v1/embeddings`, `/v1/rerank`, `/v1/messages`, `/v1/responses`, `/v1/images/*`, `/v1/audio/*`) share a single governance & telemetry boundary:

```text
1. HTTP Middlewares (:8080)
   ├── AuthMiddleware: SHA-256 API Key validation, Org/Project/App/Key context injection
   ├── RateLimitMiddleware & KeyLimitsMiddleware: RPM, actual-usage TPM, CAS concurrency cap
   └── QuotaMiddleware: Monthly budget soft warnings (80%) & hard blocks (100%)
       (All middleware blocks invoke BlockObserver -> Prometheus + blocked UsageEvent)
2. Unified Plugin Pre-Request Pipeline (`plugin.Runner.ExecuteOnRequest`)
   ├── GuardrailPlugin: Heuristic & dynamic DB guardrail evaluation (block/sanitize/log)
   ├── PIIPlugin: Algorithmic PII detection (ISO 7064, Luhn, USCC, Secrets) + multi-action
   └── Prompt Injection & Custom Plugins
3. Cache & Explicit Routing Resolver
   ├── ExactCache + SemanticCache (bypassed automatically if PII was detected)
   └── Strategy selection (explicit, failover, weighted, round_robin, canary, least_latency)
4. Outbound Execution & Same-Model Failover (Capability Sacred)
   └── Retries with Full Jitter + 3-State Circuit Breaker + Health Prober
5. Unified Plugin Post-Response & Chunk-Boundary-Safe Streaming (`ExecuteOnResponse` / `ExecuteOnStreamEvent`)
   ├── `pii.StreamRestorer`: Bounded-tail prefix buffering across split SSE chunks (no full-stream buffering)
   └── Automatic `RawChunk` invalidation when delta content is rewritten
6. Async Telemetry, TPM Accounting & Attribution
   ├── `ObserveTTFT` on first streamed token, `RecordTokens` into per-key TPM window
   └── Non-blocking `UsageEvent` emission carrying `OrgID`, `AppID`, `APIKeyID`, `UserID`, cost & anonymized audit preview
```

---

## 3. Dynamic Model Catalog & Protocol Accounting

- **Catalog Separation (`internal/provider/catalog.go`)**: Model metadata and pricing are decoupled from compiled provider adapters via `CatalogManager`, supporting runtime JSON overrides (`BG_MODEL_CATALOG_PATH`), DB `model_prices` overrides, and live upstream discovery (`ModelDiscoveryProvider.ListModels` / `GET /api/v1/providers/{id}/models/discover`).
- **Modern Token Usage (`provider.Usage`)**: Tracks `PromptTokens`, `CompletionTokens`, `TotalTokens`, plus `CachedInputTokens`, `CacheCreationTokens`, and `ReasoningTokens` (including non-buffering SSE usage extraction for `/v1/messages` & `/v1/responses`).
- **Capability Sacred**: Failover targets are strictly same-model or explicitly configured compatible targets; silent downgrades are forbidden.

---

## 4. Target Phase-2 Distributed & Enterprise Hardening Roadmap

To support large multi-replica Kubernetes deployments and full enterprise compliance, Phase-2 architectural upgrades cover:
1. **Distributed State & Cache Storage**:
   - Replace custom single-connection `internal/redisclient` with pooled `go-redis/v9` + atomic Lua scripts for distributed Key RPM, TPM, Concurrency leases, and Redis-backed spend counters (eliminating per-request `SUM()` queries on `usage_events`).
   - Replace single-key JSON semantic cache storage (`internal/cache/redis.go`) with indexed vector search (`pgvector` / Redis Stack HNSW).
2. **Fine-Grained RBAC & IdP**:
   - Align backend `RequireAdminMutation` with Project/Org scoped roles (`admin`, `team_leader`, `member`, `viewer`) and add first-run local admin bootstrap + SAML 2.0 / SCIM 2.0 sync.
3. **Cloud IAM & Multi-Replica Rule Sync**:
   - Native AWS IRSA / GCP Workload Identity support on Bedrock/Vertex adapters, and PG `LISTEN/NOTIFY` propagation for `guardrail_rules`.
