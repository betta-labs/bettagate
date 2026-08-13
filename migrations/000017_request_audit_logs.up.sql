-- +goose Up
-- Opt-in request/response payload audit trail for compliance (SOC2/GDPR) & troubleshooting.

CREATE TABLE IF NOT EXISTS request_audit_logs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id          TEXT NOT NULL,
    organization_id     UUID REFERENCES organizations(id) ON DELETE CASCADE,
    application_id      UUID REFERENCES applications(id) ON DELETE SET NULL,
    api_key_id          UUID REFERENCES api_keys(id) ON DELETE SET NULL,
    model               TEXT NOT NULL,
    upstream_model      TEXT,
    provider_id         TEXT,
    status_code         INT NOT NULL DEFAULT 200,
    prompt_tokens       INT NOT NULL DEFAULT 0,
    completion_tokens   INT NOT NULL DEFAULT 0,
    latency_ms          INT NOT NULL DEFAULT 0,
    anonymized_prompt   TEXT,
    anonymized_response TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS request_audit_logs_request_id_idx ON request_audit_logs (request_id);
CREATE INDEX IF NOT EXISTS request_audit_logs_org_id_idx     ON request_audit_logs (organization_id);
CREATE INDEX IF NOT EXISTS request_audit_logs_created_at_idx ON request_audit_logs (created_at DESC);
