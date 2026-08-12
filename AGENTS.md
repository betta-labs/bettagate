# AGENTS.md — BettaGate

Instructions for humans and coding agents working on this repository.

BettaGate is an **enterprise AI Gateway**: reliable, unified, OpenAI-compatible infrastructure for connecting, managing, routing, and observing multiple AI providers.

Long-term direction: *the control layer for enterprise AI*.  
**v0.1 focus:** be an excellent Gateway first—not a full governance platform.

---

## 1. Product North Star

### One Sentence

> First become an excellent Gateway; let real enterprise usage data tell us what the Control Plane should become.

### v0.1 Core Problem

Enterprises already use OpenAI, Anthropic, Google, domestic models, and internal AI services—but lack a unified, reliable, observable access layer.

### v0.1 Solves

1. Central provider & key management (no per-app key sprawl)
2. Unified OpenAI-compatible API
3. Explicit routing & same-model failover
4. Request observability (latency, errors, provider/model)
5. Standardized usage events (tokens, cost estimates, attribution)

### v0.1 Does Not Solve

Complex budgets, SSO/SCIM, full RBAC, auto capability downgrade, MCP gateway, RAG, agent builders, prompt marketplaces, or SaaS billing.

---

## 2. Non-Negotiable Principles

### 2.1 Model Capability Is Sacred

- **Forbidden by default:** fail over from a premium model to a cheaper/weaker model.
- **Allowed:** same-model failover across providers (e.g. Provider A → Provider B for the same model).
- **Allowed only if explicit:** operator-configured capability-compatible fallback.

Never implement "clever" silent downgrades for cost or stability.

### 2.2 Explicit Configuration

- No automatic permission changes, budget mutations, or policy rewrites by the system.
- Prefer **predictable over clever**.

### 2.3 Transparent Infrastructure

- OpenAI SDK / compatible clients should work by changing `base_url` + API key when possible.
- Preserve streaming semantics; do not break SSE to simplify accounting.

### 2.4 Usage Before Governance

- Every request must be able to produce a `UsageEvent`.
- If upstream usage is missing: set `usage_available = false`; **do not invent** precise tokens.

### 2.5 Security Is a Feature

- Hash API keys; encrypt provider credentials at rest.
- Never log raw API keys, provider secrets, or full prompts/responses by default.
- Mask secrets in UI and errors.

---

## 3. Architecture Boundaries

```text
Gateway (data plane)     Provider adapters     Domain
─────────────────────    ─────────────────    ────────────────
HTTP / streaming         OpenAI / Anthropic   Organization
Auth (API key)           Gemini / compatible  APIKey, Application
Routing                  Health check         Provider, Model
Normalize errors         Chat / Stream        RoutingRule
Emit UsageEvent                               UsageEvent
```

- **Modular Monolith**: One process, clear packages—not a mesh of microservices in v0.1.
- **Dependency Rule**:
  - `domain` must not import `gateway`, HTTP frameworks, or concrete DB drivers.
  - `gateway` depends on domain interfaces + provider interfaces.
  - `provider/*` implements upstream I/O only.
  - `repository/postgres` implements domain repository interfaces.

- **Avoid Dump Packages**:
  - Do NOT create `internal/models`, `internal/services`, `internal/utils`, `internal/helpers`, `internal/managers`.
  - Prefer domain-oriented packages under `internal/domain/<name>`.

---

## 4. Tech Stack (Locked for v0.1)

| Area | Choice |
|------|--------|
| **Language** | Go 1.24+ |
| **HTTP Router** | chi (stdlib-compatible) / stdlib `net/http` |
| **Logging** | `slog` or `uber/zap` |
| **Database** | PostgreSQL |
| **DB Driver** | `pgx/v5` (+ pool) |
| **SQL Style** | Hand-written repositories and/or `sqlc` — not GORM |
| **Migrations** | `goose` or `golang-migrate` |
| **Observability** | OpenTelemetry (traces/metrics) + structured request logger |
| **Frontend** | Next.js / TypeScript (under `web/`) |

---

## 5. How to Work in This Repo

### 5.1 Preferred Delivery Style

- **Vertical slice over horizontal abstraction**: Prefer one working path (`/healthz` → `/v1/chat/completions` → stream → usage log) before large shared "component kits".
- **Abstract on the second use**: Duplicate once if needed; extract when a second provider or second call site appears.
- **Thin wrappers only when needed**: Acceptable early: logger, config, app wiring. Avoid premature generic cache/DAO/middleware frameworks.

### 5.2 Implementation Order

```text
Scaffold 
 → Domain entities/interfaces 
 → Provider interface 
 → OpenAI adapter 
 → Gateway pipeline 
 → Streaming (SSE)
 → Usage events 
 → PostgreSQL persistence 
 → Admin APIs 
 → Dashboard UI
```

### 5.3 Streaming

Proxy upstream SSE faithfully. Collect usage after stream completion. Never block or buffer the entire stream solely for accounting.

### 5.4 Retry and Failover

Retry only idempotent/transient failures (timeouts, connection resets, selected 429/5xx). Do not retry 400/401/403 by default. Failover is infrastructure-level and same-model unless explicitly configured otherwise.

### 5.5 Tests (Priority)

- **Unit**: routing, adapters, usage calculation, retry mapping, API key validation
- **Integration**: gateway → mock provider
- **E2E**: OpenAI-compatible client → BettaGate → mock provider
- **Provider contract tests**: when adding adapters (non-stream, stream, error, timeout, usage)

### 5.6 Documentation

Keep `docs/domain-model.md`, `README.md`, `README-zh.md`, `AGENTS.md` accurate when behavior changes.

---

## 6. Coding Conventions (Go)

- Pass `context.Context` as the first argument on I/O and domain operations.
- Return wrapped errors with context (`fmt.Errorf("...: %w", err)`).
- Use structured log fields; include `request_id` on request paths.
- No panics in request handlers; convert to normalized API errors.
- Table-driven tests for pure logic (routing, cost estimate, error mapping).
- **Secrets**: Raw keys/credentials must not appear in logs, traces attributes, or error messages returned to clients.

---

## 7. API Surface (v0.1 Intent)

- **Gateway (OpenAI-compatible)**: `POST /v1/chat/completions` (stream + non-stream), `GET /v1/models`
- **Management (`/api/v1/`)**: Providers, Models, Applications, API keys, Usage/Requests read APIs

---

## 8. What Agents Must NOT Do

1. Implement silent cross-model capability downgrade.
2. Log full prompts/responses by default.
3. Store API keys or provider secrets in plaintext.
4. Split into microservices "for scale" in v0.1 without evidence.
5. Add Budget/Policy/SSO as blocking dependencies for the first working gateway.
6. Copy Agent/Session/Memory designs from personal-agent projects into this gateway core.
7. Treat subscription-account pooling (ToS-sensitive relay patterns) as a primary product path.

---

## 9. Definition of Done (v0.1 Mindset)

A change is closer to "done" when:
- It preserves **Capability Sacred** + explicit routing rules.
- It does not weaken security defaults.
- Streaming still works if the change touches the data plane.
- Usage remains correct or honestly marked unavailable.
- Docs/AGENTS updated if behavior or boundaries changed.

---

## 10. Quick Commands

```bash
make run
make test
make dev
docker-compose up -d
```
