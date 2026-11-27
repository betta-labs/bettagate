# AGENTS.md — BettaGate

Instructions for humans and coding agents working on this repository.

BettaGate is an **enterprise-grade AI Gateway and Control Plane**: high-performance, unified, multi-protocol infrastructure for connecting, routing, securing, governing, and observing multi-provider AI and Coding Agent workloads.

**Core Vision:** *The reliable, transparent control layer for enterprise AI.*

---

## 1. Product North Star & Scope

### One Sentence
> An ultra-low latency, transparent data plane combined with an explicit, observable enterprise control plane.

### Core Problems Solved
1. **Unified Multi-Provider & Multi-Dialect Infrastructure**: OpenAI, Anthropic, Google Gemini / Vertex AI, AWS Bedrock, Azure OpenAI, DeepSeek, Kimi (Moonshot), Zhipu (GLM), Qwen / Bailian (Alibaba), Qianfan (Baidu), Volcengine (ByteDance), Mistral, Cohere, Ollama, and OpenAI-compatible endpoints under `/v1/chat/completions`, `/v1/messages` (native passthrough or cross-dialect translation), `/v1/responses` (native passthrough or cross-dialect translation), `/v1/embeddings`, `/v1/rerank`, and media endpoints, backed by dynamic catalogs (`BG_MODEL_CATALOG_PATH`), upstream model discovery/sync, and per-provider `outbound_proxy` isolation (`http`/`https`/`socks5`/`socks5h`).
2. **Enterprise PII & Content Guardrails**: High-accuracy algorithmic PII inspection (ISO 7064 ID Card, Luhn Bank Card, USCC, Cloud API Keys, JWT) with multi-strategy interception (`Anonymize` 2-way session restore across text, reasoning tokens, and streamed `tool_calls` arguments; `Mask`; `Redact`; `Hash`; `Block`; `AuditOnly`) plus pre-compiled multi-replica guardrail rules via a pluggable plugin pipeline.
3. **Multi-Tier Attribution & Quota Governance**: `Organization → Project → Application → API Key` hierarchy supporting sliding-window RPM, actual-usage TPM, CAS concurrency slot controls, and Redis-backed spend tracking.
4. **Explicit Routing & Model-Capability Invariance**: Dynamic priority, weighted load-balancing, least-latency routing, and same-model cross-provider failover with PostgreSQL `LISTEN/NOTIFY` multi-replica hot sync.
5. **Observability & Audit Compliance**: Real-time token accounting, cost estimation, streaming latency (TTFT), OpenTelemetry / Prometheus telemetry, SOC2-ready audit trail export, and `bettagate doctor` operational diagnostics.

---

## 2. Non-Negotiable Principles

### 2.1 Model Capability Is Sacred
- **Forbidden by default:** Fail over from a premium model to a cheaper/weaker model (e.g., `gpt-5.2` → `gpt-4o-mini`).
- **Allowed:** Same-model failover across providers (e.g., Azure OpenAI → OpenAI for the same logical model).
- **Allowed only if explicit:** Operator-configured capability-compatible fallback with explicit rules.
- *Never implement "clever" silent downgrades for cost or stability.*

### 2.2 Transparent Infrastructure & Streaming Faithfulness
- OpenAI SDK, Anthropic SDK / Claude Code (`/v1/messages`), and compatible clients must work simply by changing `base_url` / endpoint and `api_key`.
- Streaming (SSE) must be executed in real time chunk-by-chunk. **Never buffer the full stream solely for accounting, guardrails, or cross-dialect translation.**
- PII de-anonymization on streams (`StreamRestorer`, `ReasoningRestorer`, `ToolArgRestorers`) must operate on chunks in-flight across chunk boundaries without corrupting placeholders or user typing experience.
- **Explicit Native Passthrough vs. Normalized/Translated Boundary**: Requests hitting `ExecuteRaw` without translation (`SupportsRawTarget == true` and no `X-BettaGate-Protocol-Mode: translate`) preserve verbatim upstream schemas with governance/rate-limits/usage extraction; normalized `/v1/chat/completions` and translated `/v1/messages` or `/v1/responses` flows execute the full `plugin.Runner` (Guardrails + PII) pipeline.

### 2.3 Explicit Configuration over Magic
- No automatic permission changes, silent budget mutations, or undocumented heuristic downgrades.
- Prefer **predictable over clever**.

### 2.4 Usage Before Governance
- Every request must produce a `UsageEvent`.
- If upstream usage is missing or incomplete: set `usage_available = false`; **do not invent** precise tokens.
- TPM windows and spend trackers must be fed by *actual* upstream usage when available.

### 2.5 Security Is a Feature
- API keys are hashed (SHA-256); provider credentials are encrypted at rest with AES-GCM.
- Never log raw API keys, provider secrets, proxy passwords, or plaintext prompts/responses in standard logs or error messages (`internal/observability/logger` redaction + `config.MaskURLSecret` + `provider.MaskProxyURL`).
- Always mask secrets and proxy credentials in UI payloads, admin API responses, diagnostics (`bettagate doctor`), and traces.
- Development mock SSO (`mock`) must remain disabled outside `development` unless explicitly opted in with `BG_ALLOW_MOCK_SSO=true`; production bootstrap uses `BG_ADMIN_TOKEN` (constant-time verified `POST /api/v1/auth/token-login`) or configured OAuth/OIDC SSO.
- Control plane mutations must fail closed with explicit RBAC checks (`RequireAdminMutation`, `OrgCanWrite`, `OrgAllowed`, `canManageProject`, `canWriteKey`).

---

## 3. Architecture & Package Boundaries

```text
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                              Gateway Data Plane (:8080)                                 │
│  Auth (Key Hash) ─► RPM/TPM/Conc/Spend ─► Exact/Semantic Cache ─► Prompt Injection ─►  │
│  Plugin Pipeline (Guardrail / PII) ─► Routing Resolver & Circuit Breaker ─►            │
│  Provider Adapter (or Native Raw Passthrough / Anthropic Bridge) ─► Real-Time SSE      │
└────────────────────────────────────────────────────────────────────────────────────────┘
                                           │
                                           ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                           Control Plane & Management API (:8081)                        │
│  Admin Auth (SSO / BG_ADMIN_TOKEN JWT) ─► Platform RBAC (admin/team_leader/member/     │
│  viewer) + Org (org_admin/member) & Project Memberships ─► Repositories + PG NOTIFY    │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

### Dependency Rules
- **Modular Monolith**: One clean Go process with optional CLI subcommands (`bettagate doctor`).
- **`cmd/bettagate/`**: Binary entry point and operational CLI diagnostics (`doctor`).
- **`internal/app/`**: Composition root owning lifecycle, auto-migrations (`database.go`), multi-replica PG `LISTEN/NOTIFY` watchers, HTTP servers, and graceful shutdown. Domain/gateway packages must never import `internal/app`.
- **`internal/domain/<name>/`**: Pure business entities, value objects, and repository interfaces. Must not import HTTP routers, `chi`, or concrete DB drivers.
- **`internal/gateway/`**: Data plane request pipeline (`pipeline/`), HTTP/SSE & cross-dialect handlers (`handler/`), middlewares (`middleware/`), pre-compiled guardrail engine & PG watcher (`guardrail/`), normalized errors (`normalize/`), and streaming helpers (`streaming/`).
- **`internal/gateway/plugin/`**: Pluggable interceptor lifecycle (`OnRequest`, `OnResponse`, `OnStreamEvent`, `OnStreamComplete`).
- **`pkg/pii/`**: Zero-dependency, pure algorithmic PII detection, masking rules, and boundary-safe `StreamRestorer`.
- **`internal/provider/<name>/`**: Upstream I/O adapters implementing `provider.Provider` (wired via `provider.DefaultFactory` & `internal/provider/register`, supporting per-provider `outbound_proxy`).
- **`internal/routing/`, `internal/cache/`, `internal/redisclient/`**: Route resolution/selectors/PG watcher, exact & semantic caching, and pooled `go-redis/v9` client with graceful in-memory fallback.
- **`internal/server/handler/`**: Control plane HTTP handlers enforcing fine-grained platform, org, and project RBAC.
- **`internal/repository/postgres/`**: Hand-written PostgreSQL implementations using `pgx/v5`.
- **`web/`**: Next.js 16 + React 19 console adhering to `web/DESIGN-SYSTEM.md` ("Paper & Ink").

### Avoid Dump Packages
- Do NOT create `internal/models`, `internal/services`, `internal/utils`, `internal/helpers`.
- Domain-oriented organization only (`internal/domain/apikey`, `internal/domain/routing`, etc.).

---

## 4. Tech Stack (Locked)

| Area | Choice |
|------|--------|
| **Language** | Go 1.26+ (`go.mod`) |
| **HTTP Router** | chi (`github.com/go-chi/chi/v5`) / stdlib `net/http` |
| **Logging** | `internal/observability/logger` (`go.uber.org/zap` with structured redaction) |
| **Database** | PostgreSQL + `pgx/v5` connection pool |
| **Cache / Rate Limit / Sync** | Pooled `go-redis/v9` + in-memory sliding-window fallback + PG `LISTEN/NOTIFY` multi-replica sync (`routing`, `guardrails`, `providers`) |
| **Migrations** | Ordered idempotent SQL migrations under `migrations/000001..N_*.up.sql` / `.down.sql` (applied via `internal/app/database.go` or `golang-migrate`) |
| **Observability** | OpenTelemetry metrics/traces + Prometheus `/metrics` |
| **Frontend** | Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS v4 + "Paper & Ink" CSS design tokens |

---

## 5. Working Conventions for Agents

### 5.1 Pluggable Plugin Pipeline
- Add content inspection, prompt safety, and compliance checks as **Plugins** (`internal/gateway/plugin/`) implementing `OnRequest`, `OnResponse`, `OnStreamEvent`, and `OnStreamComplete`.
- Do not clutter the core request loop with provider-specific or policy-specific hacks.

### 5.2 Go Coding Standards
- Pass `context.Context` as the first parameter on all I/O and domain operations.
- Wrap errors with descriptive context: `fmt.Errorf("component: action failed: %w", err)`.
- Log via `internal/observability/logger` (with `request_id` attached) — never introduce raw `log/slog` or unredacted secret prints.
- No panics in request handlers; return normalized `GatewayError`.
- Keep the gateway data plane fast: P50 latency overhead must remain sub-millisecond.
- Always construct outbound provider HTTP clients through `provider.DefaultFactory` / `provider.ParseAndBuildHTTPClient` so `tracingTransport` and `outbound_proxy` are honored uniformly.

### 5.3 Web Console ("Paper & Ink" Design System)
- Follow `web/DESIGN-SYSTEM.md`: Paper background, ink text, single restrained accent (ink-blue).
- Flat surfaces, hairline borders (`1px solid var(--border)`), `6px` radius (`--radius: 6px`).
- Use standardized UI components (`PageHeader`, `Card`, `DataTable`, `StatusPill`, `Button`, `Modal`, `EmptyState`, `useToast`) and CSS variables (`globals.css`).
- Prohibit inline unstyled HTML inputs or ad-hoc background colors (`--surface-sunken` should not be used as raw nested blocks).

---

## 6. What Agents Must NOT Do

1. **Implement silent cross-model capability downgrade** (e.g. falling back to a weaker model without explicit operator configuration).
2. **Log or expose raw API keys, provider secrets, proxy passwords, or full unmasked prompts/responses**.
3. **Store API keys or provider secrets in plaintext**.
4. **Buffer full SSE streams solely for token accounting, guardrails, or dialect translation**.
5. **Invent token counts when upstream usage is absent** (always set `usage_available = false`).
6. **Split into microservices** without profiling or clear architectural evidence.
7. **Introduce sub2api / personal subscription account pooling relay anti-patterns**.
8. **Enable mock SSO in non-development environments** (`BG_ENV != development`) or bypass fail-closed control-plane RBAC checks (`OrgCanWrite` / `RequireAdminMutation` / `canManageProject`).
9. **Mount raw `migrations/` directories containing `*.down.sql` into Postgres `/docker-entrypoint-initdb.d`** (which executes all `.sql` files alphabetically).

---

## 7. Definition of Done

A change is considered complete when:
- **Capability Sacred**, fail-closed RBAC, and explicit routing invariants are strictly preserved.
- Streaming (SSE) works end-to-end without buffering.
- Unit tests pass for all modified packages (e.g., `go test -v -count=1 ./cmd/bettagate/... ./internal/gateway/... ./internal/server/handler/... ./internal/config/... ./pkg/pii/...`; run `internal/provider` contract tests, `internal/auth/sso`, `tests/e2e/...` with loopback/DB available or report exact scope if filtered in restricted environments).
- Server binary compiles (`go build ./cmd/bettagate`) and never leaves stale compiled binaries tracked/untracked inside `cmd/bettagate/`.
- Frontend builds cleanly (`cd web && npm run build`) with zero TypeScript/lint errors.
- Security and masking defaults are maintained (`MaskSecret`, `MaskURLSecret`, `MaskProxyURL`).
- Repository documentation (`AGENTS.md`, `README.md`, `README-zh.md`) reflects any structural, CLI, or architectural changes.
