# BettaGate Domain Model v0.1

> Status: **Normative for v0.1**  
> Language: English  
> Related: [PRD](./PRD.md) · [Architecture](./architecture.md) · [AGENTS.md](../AGENTS.md)

This document defines the core domain for BettaGate v0.1: an enterprise AI Gateway focused on **connection, routing, observability, and usage**, not full governance.

---

## 1. Design Principles

| Principle | Meaning |
|-----------|---------|
| **Gateway First** | Ship a stable, compatible, transparent, observable gateway before policy/budget engines. |
| **Model Capability Is Sacred** | Never silently degrade model capability for cost or availability. Failover is same-model (or explicitly configured compatible targets) only. |
| **Explicit Configuration** | Routing, failover, and limits are configured by operators—not inferred by clever automation. |
| **Usage Before Governance** | Every request produces a normalized `UsageEvent`. Budgets and policies come later, on top of this data. |
| **Provider Agnostic** | Core concepts are Provider, Model, Capability, Request, Response—not vendor brand names as the domain center. |
| **Transparent Infrastructure** | Prefer request semantics that OpenAI-compatible clients can use with minimal code changes. |
| **Predictable over Clever** | No automatic cross-capability model switching, no silent permission or budget changes. |

---

## 2. Scope

### In scope (v0.1 first-class entities)

- `Organization`
- `APIKey`
- `Application`
- `Provider` (+ credential isolation)
- `Model` (registry)
- `RoutingRule`
- `Request` (runtime)
- `UsageEvent` (persisted)

### Explicitly out of scope for v0.1 domain

- `User` as a required entity (auth is API-key only)
- `Project` / `Department` as first-class entities (use `metadata` / tags)
- Budget, Policy engine, RBAC, SSO, SCIM
- Automatic premium → cheap model fallback
- Full prompt/response content logging (default off; future opt-in only)
- MCP gateway, agent identity, billing/subscription product

---

## 3. Entity Relationship (logical)

```text
Organization
├── APIKey ──────────────► Application (optional)
├── Application
├── Provider
│     └── Model
└── RoutingRule

Request (runtime)
    └── UsageEvent (persisted)
```

### Request Flow Path

```text
Client
  → APIKey (auth)
  → BettaGate
  → RoutingRule (resolve model)
  → Model + Provider + Credential
  → Provider Adapter → Upstream
  → Response normalization
  → UsageEvent
  → Client
```

---

## 4. Entities

### 4.1 Organization

Top-level tenant boundary. All business data is scoped by `organization_id`.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | |
| `name` | string | required, ≤128 | Display name |
| `slug` | string | unique, ≤64 | Stable identifier |
| `status` | enum | `active` \| `disabled` | |
| `created_at` | timestamp | required | |
| `updated_at` | timestamp | required | |
| `metadata` | JSON | optional | Extension bag |

**Rules:**
- v0.1 may run as a single organization; multi-org is supported by the domain model.
- No cross-organization data access in v0.1 APIs.

---

### 4.2 APIKey

Downstream client credential. Plaintext is shown only once at creation.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | |
| `organization_id` | UUID | FK, required | |
| `name` | string | required, ≤128 | Human label |
| `key_prefix` | string | ≤16 | e.g. `sk-betta-` for UI |
| `key_hash` | string | required, unique | Hash only; never store plaintext |
| `status` | enum | `active` \| `revoked` \| `disabled` | |
| `application_id` | UUID | FK, nullable | Optional bind to Application |
| `last_used_at` | timestamp | nullable | |
| `expires_at` | timestamp | nullable | Optional in v0.1 |
| `created_at` | timestamp | required | |
| `metadata` | JSON | optional | e.g. `{"env":"production"}` |

**Rules:**
- Suggested key format: `sk-betta-<random>`.
- Hash algorithm: choose one project-wide (e.g. HMAC-SHA256 or argon2id) and document it.
- Never log or return the full key after creation.
- At most one Application binding per key; unbound keys are allowed.

---

### 4.3 Application

Logical consumer of the gateway (CLI, IDE, backend service, agent). Used for usage attribution.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | |
| `organization_id` | UUID | FK, required | |
| `name` | string | required, ≤128 | e.g. Claude Code, Internal Agent |
| `type` | string | optional, ≤64 | e.g. `cli`, `ide`, `backend`, `agent` |
| `description` | string | optional | |
| `status` | enum | `active` \| `disabled` | |
| `created_at` | timestamp | required | |
| `updated_at` | timestamp | required | |
| `metadata` | JSON | optional | |

**Rules:**
- Enables answers such as "which application consumed the most tokens?" beyond API key alone.

---

### 4.4 Provider

Upstream model service configuration.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | |
| `organization_id` | UUID | FK, required | |
| `name` | string | required, ≤128 | e.g. `openai-primary` |
| `type` | enum | `openai` \| `anthropic` \| `gemini` \| `openai-compatible` | |
| `base_url` | string | required | Upstream base URL |
| `status` | enum | `active` \| `disabled` \| `unhealthy` | |
| `created_at` | timestamp | required | |
| `updated_at` | timestamp | required | |
| `metadata` | JSON | optional | |

#### Credential (isolated from Provider logic)

Do not embed secrets as a plain field on Provider as the long-term model. Isolate credentials so rotation, multi-credential, and secret managers remain possible.

| Field | Type | Notes |
|-------|------|-------|
| `id` | UUID | PK |
| `provider_id` | UUID | FK |
| `credential_type` | enum | v0.1: `api_key` |
| `encrypted_secret` | bytes/string | Encrypted at rest; never expose to clients or logs |
| `status` | enum | `active` \| `disabled` |
| `created_at` / `updated_at` | timestamp | |

**Rules:**
- v0.1: one active credential per provider is sufficient.
- Health may be updated by probes or passive traffic signals (implementation detail).

---

### 4.5 Model (Model Registry)

Canonical catalog entry for a model under a provider.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | Internal model ID |
| `organization_id` | UUID | FK, required | |
| `provider_id` | UUID | FK, required | |
| `provider_model_id` | string | required | Upstream id, e.g. `gpt-4o` |
| `display_name` | string | required | UI name |
| `context_window` | int | optional | |
| `capabilities` | set/JSON | required | See below |
| `input_price` | decimal | optional | Per 1M input tokens |
| `output_price` | decimal | optional | Per 1M output tokens |
| `currency` | string | default `USD` | |
| `status` | enum | `active` \| `disabled` | |
| `metadata` | JSON | optional | |
| `created_at` / `updated_at` | timestamp | | |

#### Capabilities (v0.1 minimum)

```text
text
vision
tool_calling
reasoning
structured_output
streaming
```

**Rules:**
- Internal `id` ≠ `provider_model_id`.
- Client model string is resolved via `RoutingRule` to a concrete Model + Provider.
- Pricing supports `estimated_cost` only; never invent precise upstream usage when unavailable.

---

### 4.6 RoutingRule

Explicit mapping from client-facing model name to upstream targets.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | |
| `organization_id` | UUID | FK, required | |
| `name` | string | optional | |
| `match_model` | string | required | Client model name/alias |
| `strategy` | enum | `explicit` \| `failover` \| `weighted` \| `round_robin` \| `canary` | See below |
| `targets` | ordered list | required | Provider/Model targets |
| `status` | enum | `active` \| `disabled` | |
| `created_at` / `updated_at` | timestamp | | |
| `metadata` | JSON | optional | |

#### Target Example

```json
[
  { "provider_id": "...", "model_id": "...", "priority": 1 },
  { "provider_id": "...", "model_id": "...", "priority": 2 }
]
```

#### Target Conditions (conditional routing / canary)

Each target may declare `conditions` — a map of request attributes to expected
values. A target is eligible only when every condition key matches a request
attribute (from `X-BettaGate-*` request headers, lowercased); comma-separated
values act as OR and matching is case-insensitive:

```json
[
  { "provider_id": "...", "model_id": "...", "priority": 1, "weight": 90 },
  { "provider_id": "...", "model_id": "...", "priority": 2, "weight": 10,
    "conditions": { "tier": "gold,platinum" } }
]
```

- `explicit`: single primary target.
- `failover`: infrastructure-level only; same model (or operator-declared
  capability-compatible targets). No default premium → cheap.
- `weighted` / `round_robin`: Nginx-style smooth weighted distribution.
- `canary`: conditional weighted split — combine `conditions` + `weight` to send
  a small share of matching traffic to a new target.

**Rules (Capability Sacred):**
- `explicit`: single primary target.
- `failover`: infrastructure-level only; same model (or operator-declared capability-compatible targets). No default premium → cheap.
- Weighted load balancing (`weighted` / `round_robin` / `canary`) is supported.

---

### 4.7 Request (runtime)

In-flight representation of one gateway call. Full body persistence is not required.

| Field | Notes |
|-------|-------|
| `request_id` | Globally unique; propagates end-to-end |
| `organization_id` | FK |
| `api_key_id` | FK |
| `application_id` | nullable |
| `model_requested` | Client-supplied model string |
| `model_id` / `provider_id` | After resolution |
| `started_at` | Timestamp |
| `status` | e.g. `success`, `error`, `timeout`, `cancelled` |
| `error_code` | nullable |
| `latency_ms` | Execution time |
| `metadata` | tags from client or middleware |

**Rules:**
- Default: do not persist full prompt/response content.
- Persist usage and operational metadata via `UsageEvent`.

---

### 4.8 UsageEvent (first-class, must persist)

Foundation for analytics, future budgets, audit, and FinOps.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| `id` | UUID | PK | |
| `request_id` | string | required, indexed | |
| `organization_id` | UUID | FK, required | |
| `api_key_id` | UUID | FK, nullable | |
| `application_id` | UUID | FK, nullable | |
| `user_id` | UUID | nullable | Reserved; unused in v0.1 auth |
| `provider_id` | UUID | FK, nullable | |
| `model_id` | UUID | FK, nullable | |
| `input_tokens` | int | ≥0 | |
| `output_tokens` | int | ≥0 | |
| `total_tokens` | int | ≥0 | |
| `usage_available` | bool | required | Whether upstream provided complete usage |
| `estimated_cost` | decimal | nullable | |
| `currency` | string | default `USD` | |
| `latency_ms` | int | nullable | |
| `status` | string | required | |
| `error_code` | string | nullable | |
| `metadata` | JSON | optional | project, env, agent, etc. |
| `created_at` | timestamp | required, indexed | |

**Rules:**
- For streaming: emit `UsageEvent` after the stream completes; never break streaming to force accounting mid-stream.
- If `usage_available = false`, do not fabricate precise token counts; cost may be null or clearly marked as estimate.

---

## 5. Status Enums Summary

| Object | Statuses |
|--------|----------|
| Organization, Application, Model, RoutingRule | `active`, `disabled` |
| APIKey | `active`, `revoked`, `disabled` |
| Provider | `active`, `disabled`, `unhealthy` |
| Request / UsageEvent.status | `success`, `error`, `timeout`, `cancelled` (extensible) |

---

## 6. Metadata Strategy

v0.1 must support a JSON metadata bag on relevant entities and on `UsageEvent`. Typical future keys (not first-class columns yet):

```text
project, team, environment, repository, agent, session, task
```

This avoids premature modeling of Project while preserving attribution for later phases.

---

## 7. Security Constraints (Domain Level)

- **API keys**: hash at rest; mask in UI; never log raw values.
- **Provider credentials**: encrypt at rest; never return to clients; never log.
- **Request content**: no full prompt/response logging by default.
- **Future content logging**: explicit opt-in + retention policy only.

---

## 8. Non-Goals Reminder

v0.1 domain does not include:
- Complex budgets or department/project budgets
- Auto model downgrade
- AI policy engine
- SSO/SCIM or full RBAC
- Agent governance, MCP gateway, RAG, agent/workflow builders, or SaaS billing

Those layers consume `UsageEvent` and identity data in later versions—they do not redefine the v0.1 core.

---

## 9. Changelog

| Version | Date | Notes |
|---------|------|-------|
| v0.1 | 2026-08 | Initial normative domain model definition |
