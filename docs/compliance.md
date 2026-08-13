# BettaGate Compliance Readiness

> Status: **readiness mapping** — BettaGate is not yet SOC 2 certified. This
> document maps enterprise controls to implemented capabilities and lists what
> remains before formal audit.

## SOC 2 Trust Services Criteria (mapping)

| Control area | BettaGate capability | Status |
|---|---|---|
| CC6.1/6.3 Access provisioning & revocation | SSO (GitHub/Google/OIDC), admin bearer token, RBAC (viewer/admin), org members with member/admin roles, API-key hashing (SHA-256) | ✅ implemented |
| CC6.6 Logical access security | AES-256-GCM encrypted provider credentials, masked keys, secrets never logged, fail-closed org access | ✅ implemented |
| CC7.1/7.2 Monitoring & detection | Structured redacted logs with request_id/trace_id, Prometheus metrics, OTel OTLP export, circuit breaker + failover telemetry | ✅ implemented |
| CC7.3 Anomaly response | Rate limiting (RPM), budget quotas (key/app/org), guardrails (prompt injection/PII), webhook alerts | ✅ implemented |
| CC8.1 Change management | Git-based change control, CI (vet/test/gofmt), admin_events audit of control-plane mutations | ✅ implemented |
| CC9.1 Risk mitigation | Same-model failover, health probing, semantic/exact caching, multi-instance routing sync (PG NOTIFY), Redis shared circuit/health | ✅ implemented |
| A1.2/A1.3 Availability | Health probes, 3-state circuit breaker, graceful Redis fallback, graceful shutdown, Docker/K8s-ready | ✅ implemented |

## GDPR / Data Protection

- **Data minimization**: full prompts/responses are never stored by default;
  only anonymized PII placeholders leave the gateway; usage events store
  metadata only.
- **Retention**: `BG_RETENTION_DAYS` prunes `usage_events` and `admin_events`
  older than the window (daily background job, default disabled).
- **Export**: request audit trail available via `/api/v1/usage/requests` and
  `/api/v1/audit/events`; bulk CSV export is a planned enhancement.
- **PII handling**: PII is masked before reaching providers and restored only
  on the response path; PII-carrying requests are excluded from caching.

## Remaining before formal audit

- SAML/SCIM provisioning and directory sync
- Formal audit-log export (CSV/JSON) with retention attestation
- Key rotation UX and automatic credential rotation
- Penetration testing and vulnerability management pipeline
- Legal counsel review of the audit package
