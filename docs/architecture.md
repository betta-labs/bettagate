# BettaGate Architecture & System Design

## 1. System Overview

BettaGate follows a **Modular Monolith** pattern, isolating concerns between the Data Plane (Gateway Proxy on `:8080`) and Control Plane (Admin REST Server on `:8081` + Next.js Web Dashboard on `:3000`).

```text
                  ┌─────────────────────────────────┐
                  │    Enterprise Web Dashboard     │
                  │   (Next.js 14 — Dark Mode GUI)  │
                  └────────────────┬────────────────┘
                                   │ :8081 Admin REST API
                  ┌────────────────▼────────────────┐
                  │     BettaGate Gateway Core      │
                  │  Auth · PII · Routing · Usage   │
                  │   (7-Step Data Pipeline — Go)   │
                  └────────┬───────────────┬────────┘
                           │               │
               PostgreSQL 16               ▼
                (pgx Pool)           AI Providers
                            (OpenAI / Anthropic / Gemini / Compatible)
```

---

## 2. The 7-Step Data Pipeline

Every request flowing through `/v1/chat/completions` (streaming SSE or non-streaming) executes through the 7-step Data Pipeline:

```text
1. Auth & Context Injection
   └── Validate SHA-256 API Key hash, check key status, inject OrgID / KeyID into context.
2. PII Anonymization
   └── Match sensitive patterns (emails, phone numbers, SSNs) and replace with anonymized placeholders.
3. Route Resolution
   └── Lookup ResolvedRoute for requested model alias; filter healthy targets.
4. Provider Lookup
   └── Decrypt provider credentials (AES-256-GCM) and instantiate/retrieve Provider adapter.
5. Outbound Execution & Failover
   └── Call upstream API. On 429/500-504, apply Full Jitter backoff; failover to next target.
6. PII Deanonymization
   └── Restore anonymized placeholders in completion text or SSE stream chunks.
7. Async Telemetry & Usage Event
   └── Emit UsageEvent to non-blocking channel after stream drain; record Prometheus metrics.
```

---

## 3. Same-Model Failover & Circuit Breaker

### 3.1 Non-Degradation Guarantee (Capability Sacred)
Failover targets in a `ResolvedRoute` are strictly configured for identical model capabilities (e.g., `gpt-4o` on OpenAI US-East vs `gpt-4o` on Azure OpenAI). BettaGate **never** silently downgrades to cheaper or weaker models.

### 3.2 3-State Circuit Breaker
- **Closed**: Requests pass through normally.
- **Open**: After 3 consecutive retryable errors or a single `401 Unauthorized`, the target circuit trips to Open for 60 seconds. Requests skip this target immediately.
- **Half-Open**: After 60s cooldown, allows 1 probe request through. If successful, resets to Closed; if failed, resets Open timer.

### 3.3 Smooth Weighted Round-Robin (WRR)
Implemented Nginx-style Smooth WRR for weighted load distribution across healthy targets, preventing thundering herds and burst traffic.
