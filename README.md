# BettaGate

**Enterprise AI Gateway** — reliable, unified, OpenAI-compatible infrastructure to connect, manage, route, and observe multiple AI providers.

[English](README.md) · [简体中文](README-zh.md)

> **North Star:** First become an excellent Gateway; let real usage data tell us what the Control Plane should become.

---

## Why BettaGate?

Enterprises already run OpenAI, Anthropic, Gemini, domestic models, and internal AI services side by side. What they often lack is a single access layer that is:

- **Unified** — one OpenAI-compatible endpoint for `/v1/chat/completions` (stream SSE) and `/v1/embeddings`
- **Reliable** — 3-state circuit breaking (Closed/Open/Half-Open), exponential backoff retries, Redis distributed state, and **same-model** failover
- **Enterprise Financial Guardrails** — Requests Per Minute (RPM) rate limiting and Monthly Budget Quotas with Soft (80%) warning and Hard (100%) block limits
- **Secure & Compliant** — Enterprise OIDC / OAuth2 Single Sign-On (SSO), AES-256-GCM encrypted provider credentials at rest, SHA-256 hashed API keys, and Prompt Injection / Jailbreak Guardrails
- **Real-Time Alerts** — HMAC-SHA256 signed Webhook notification engine for circuit trips, budget alerts, and guardrail blocks
- **Honest about capability** — **Model Capability Is Sacred**: no silent downgrades from premium models to cheaper/weaker ones

---

## Architecture Overview

```text
               ┌─────────────────────────────────┐
               │    Enterprise Web Dashboard     │
               │   (Next.js 14 — Dark Mode GUI)  │
               └────────────────┬────────────────┘
                                │ :8081 Admin REST API & SSO
               ┌────────────────▼────────────────┐
               │     BettaGate Gateway Core      │
               │  Auth · Guardrail · Routing     │
               │   (7-Step Data Pipeline — Go)   │
               └────────┬───────────────┬────────┘
                        │               │
            PostgreSQL 16 & Redis        ▼
             (pgx Pool & Stores)   AI Providers
                         (OpenAI / Anthropic / Gemini / Compatible)
```

### 7-Step Data Pipeline Architecture

```text
Client Request
  ├── 1. Validation & Auth Context Injection (SHA-256 API Key & Quota Check)
  ├── 2. Security & Validation (Prompt Injection Guardrails & PII Anonymization)
  ├── 3. Route Resolution (Priority + Nginx Smooth WRR)
  ├── 4. Provider Lookup & Credential Decryption (AES-256-GCM)
  ├── 5. Outbound Execution (Retryable 429/500-504 Backoff & Same-Model Failover)
  ├── 6. PII Deanonymization (Streaming & Non-Streaming Chunk Restoration)
  └── 7. Async Usage Event & Telemetry Emission (Non-blocking Channel Drain & Webhooks)
```

---

## Key Features

| Capability | Detail |
|------------|--------|
| **OpenAI Compatibility** | Full `/v1/chat/completions` (streaming SSE + non-streaming), `/v1/embeddings` (RAG vectors), and `/v1/models` support |
| **Provider Adapters** | Native OpenAI (tool calls + vision), Anthropic Messages API (tool use + vision + streaming tool events), Google Gemini & Vertex AI (function calling + vision + service-account auth), DeepSeek, and OpenAI-Compatible upstreams; plus Azure OpenAI, AWS Bedrock (SigV4 + ConverseStream SSE), Qwen, Zhipu, Kimi, Qianfan, Bailian, Volcengine, Mistral, Cohere, Ollama, Yi, Baichuan, Hunyuan |
| **Same-Model Failover** | Automatic rotation across provider targets for identical models; zero silent model degradation |
| **Conditional Routing & Canary** | Target-level conditions matched against `X-BettaGate-*` request headers (tier/canary/etc.), plus `weighted` / `round_robin` / `canary` strategies for gradual traffic splits |
| **Distributed Rate Limiting & Circuit State** | Redis-backed sliding window RPM limiter and shared 3-state circuit state across replicas, with graceful in-memory fallback and health probing |
| **Monthly Budget Quotas** | Per-Organization budgets via `/api/v1/budgets` (Soft 80% warning header + Hard 100% block), backed by model-price cost estimation on every usage event |
| **Prompt Injection Guardrails** | Built-in heuristic jailbreak defense (DAN, system prompt leak) plus persisted custom rules, applied on **both** streaming and non-streaming paths with `block`, `log`, and `sanitize` actions |
| **Semantic Cache** | Cosine-similarity response cache (in-memory or Redis-shared) that short-circuits deterministic, tool-free, PII-free requests — lower cost and latency; configurable threshold/TTL, cache-hit usage events and metrics |
| **Enterprise SSO Login** | Single Sign-On via GitHub, Google, and Custom OIDC with Just-In-Time (JIT) user provisioning and JWT cookies |
| **Webhook Notifications** | HMAC-SHA256 signed real-time Webhook alert engine with exponential backoff retries |
| **Web Dashboard Console** | Modern Next.js 14 Dark Mode GUI for Providers, API Keys, Routing Rules, Models, Guardrails, Webhooks, Budgets, Prompts, Projects, and Usage Audit |
| **i18n** | Lightweight en/zh console switching (no dependencies), persisted per browser |
| **Security & Privacy** | AES-256-GCM provider key encryption, SHA-256 hashed API keys, zero-prompt storage default |

---

## Quick Start

### 1. Run with Docker Compose

```bash
git clone https://github.com/betta-labs/bettagate.git
cd bettagate

# Start Postgres 16, Redis, BettaGate Gateway (:8080/:8081), and Web Console (:3000)
docker-compose up -d
```

Access the Web Console at `http://localhost:3000`.

### 2. Run Locally with Makefile

```bash
# Run tests
make test

# Start Gateway Backend
make run
```

### 3. Use OpenAI Python SDK

```python
from openai import OpenAI

# Point OpenAI client to BettaGate Gateway
client = OpenAI(
    base_url="http://localhost:8080/v1",
    api_key="sk-betta-live-key123"
)

response = client.chat.completions.create(
    model="gpt-4o",
    messages=[{"role": "user", "content": "Hello BettaGate!"}]
)

print(response.choices[0].message.content)
```

---

## API Specification

- **OpenAPI 3.0 Spec**: Available at [`pkg/api/openapi/openapi.yaml`](pkg/api/openapi/openapi.yaml)
- **Data Plane**: `POST /v1/chat/completions`, `/v1/embeddings`, `/v1/images/generations`, `/v1/audio/speech`, `/v1/audio/transcriptions`, `/v1/messages` (+ `/count_tokens`), `/v1/responses`, `GET /v1/models`
- **Control Plane**: `http://localhost:8081/api/v1` (Providers, API Keys, Routing Rules, Models, Guardrails, Webhooks, Auth/SSO, Usage)
- **Metrics & Health**: `GET http://localhost:8081/metrics`, `GET http://localhost:8081/healthz`
