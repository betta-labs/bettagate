-- +goose Up
-- BettaGate v0.1.0 Unified Initial Schema

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ---------------------------------------------------------------------------
-- 1. organizations
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS organizations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL,
    slug        TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'active'
                  CHECK (status IN ('active', 'disabled')),
    metadata    JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT organizations_slug_key UNIQUE (slug)
);

INSERT INTO organizations (id, name, slug, status)
VALUES ('00000000-0000-0000-0000-000000000001'::uuid, 'Default Organization', 'default-org', 'active')
ON CONFLICT (slug) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 2. users
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    role          TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('platform_admin', 'user')),
    status        TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    metadata      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- 3. user_organizations
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS user_organizations (
    user_id         UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    role            TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('org_admin', 'member')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, organization_id)
);

CREATE INDEX IF NOT EXISTS user_organizations_user_id_idx ON user_organizations (user_id);
CREATE INDEX IF NOT EXISTS user_organizations_organization_id_idx ON user_organizations (organization_id);

-- Backfill: existing users become members of default org
INSERT INTO user_organizations (user_id, organization_id)
SELECT id, '00000000-0000-0000-0000-000000000001'::uuid FROM users
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------------------
-- 4. applications
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS applications (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name             TEXT        NOT NULL,
    type             TEXT,
    description      TEXT,
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled')),
    monthly_budget_usd NUMERIC(20, 10),
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS applications_organization_id_idx ON applications (organization_id);

-- ---------------------------------------------------------------------------
-- 5. projects
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS projects (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name            VARCHAR(128) NOT NULL,
    type            VARCHAR(64),
    description     TEXT,
    status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT projects_org_name_key UNIQUE (organization_id, name)
);

CREATE INDEX IF NOT EXISTS projects_organization_id_idx ON projects (organization_id);

-- ---------------------------------------------------------------------------
-- 6. api_keys (plaintext never stored)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS api_keys (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    application_id   UUID        REFERENCES applications (id) ON DELETE SET NULL,
    project_id       UUID        REFERENCES projects (id) ON DELETE SET NULL,
    name             TEXT        NOT NULL,
    key_prefix       TEXT        NOT NULL DEFAULT 'sk-betta-live-',
    key_hash         TEXT        NOT NULL,
    masked_key       TEXT        NOT NULL DEFAULT '',
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'revoked', 'disabled')),
    max_rpm          INT,
    max_tpm          INT,
    monthly_budget_usd NUMERIC(20, 10),
    last_used_at     TIMESTAMPTZ,
    expires_at       TIMESTAMPTZ,
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT api_keys_key_hash_key UNIQUE (key_hash)
);

CREATE INDEX IF NOT EXISTS api_keys_organization_id_idx ON api_keys (organization_id);
CREATE INDEX IF NOT EXISTS api_keys_application_id_idx ON api_keys (application_id);
CREATE INDEX IF NOT EXISTS api_keys_project_id_idx ON api_keys (project_id);
CREATE INDEX IF NOT EXISTS api_keys_status_idx ON api_keys (status);

-- ---------------------------------------------------------------------------
-- 7. providers (decoupled type string allows custom OpenAI-compatible vendor types)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS providers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name             TEXT        NOT NULL,
    type             TEXT        NOT NULL,
    base_url         TEXT        NOT NULL,
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled', 'unhealthy')),
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT providers_org_name_key UNIQUE (organization_id, name)
);

CREATE INDEX IF NOT EXISTS providers_organization_id_idx ON providers (organization_id);
CREATE INDEX IF NOT EXISTS providers_status_idx ON providers (status);

-- ---------------------------------------------------------------------------
-- 8. provider_credentials (secrets isolated; app-layer encryption)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS provider_credentials (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id       UUID        NOT NULL REFERENCES providers (id) ON DELETE CASCADE,
    credential_type   TEXT        NOT NULL DEFAULT 'api_key'
                        CHECK (credential_type IN ('api_key')),
    encrypted_secret  BYTEA       NOT NULL,
    status            TEXT        NOT NULL DEFAULT 'active'
                        CHECK (status IN ('active', 'disabled')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT provider_credentials_provider_id_key UNIQUE (provider_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS provider_credentials_provider_id_key ON provider_credentials (provider_id);

-- ---------------------------------------------------------------------------
-- 9. models (registry)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS models (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id    UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    provider_id        UUID        NOT NULL REFERENCES providers (id) ON DELETE CASCADE,
    provider_model_id  TEXT        NOT NULL,
    display_name       TEXT        NOT NULL,
    context_window     INTEGER,
    capabilities       JSONB       NOT NULL DEFAULT '[]'::jsonb,
    input_price        NUMERIC(20, 10),
    output_price       NUMERIC(20, 10),
    currency           TEXT        NOT NULL DEFAULT 'USD',
    status             TEXT        NOT NULL DEFAULT 'active'
                         CHECK (status IN ('active', 'disabled')),
    metadata           JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT models_provider_upstream_key UNIQUE (provider_id, provider_model_id)
);

CREATE INDEX IF NOT EXISTS models_organization_id_idx ON models (organization_id);
CREATE INDEX IF NOT EXISTS models_provider_id_idx ON models (provider_id);
CREATE INDEX IF NOT EXISTS models_status_idx ON models (status);

-- ---------------------------------------------------------------------------
-- 10. routing_rules
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS routing_rules (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name             TEXT,
    match_model      TEXT        NOT NULL,
    strategy         TEXT        NOT NULL DEFAULT 'explicit'
                       CHECK (strategy IN ('explicit', 'failover', 'weighted', 'round_robin', 'canary')),
    targets          JSONB       NOT NULL DEFAULT '[]'::jsonb,
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled')),
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS routing_rules_organization_id_idx ON routing_rules (organization_id);
CREATE INDEX IF NOT EXISTS routing_rules_match_model_idx ON routing_rules (organization_id, match_model);
CREATE INDEX IF NOT EXISTS routing_rules_status_idx ON routing_rules (status);

-- LISTEN/NOTIFY trigger on routing_rules
CREATE OR REPLACE FUNCTION bettagate_notify_routing() RETURNS trigger AS $$
DECLARE
    payload json;
BEGIN
    payload := json_build_object(
        'rule_id',     COALESCE(NEW.id::text, OLD.id::text),
        'org_id',      COALESCE(NEW.organization_id::text, OLD.organization_id::text),
        'match_model', COALESCE(NEW.match_model, OLD.match_model)
    );
    PERFORM pg_notify('bettagate_routing_changed', payload::text);
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS routing_rules_notify ON routing_rules;
CREATE TRIGGER routing_rules_notify
AFTER INSERT OR UPDATE OR DELETE ON routing_rules
FOR EACH ROW EXECUTE FUNCTION bettagate_notify_routing();

-- ---------------------------------------------------------------------------
-- 11. guardrails
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS guardrails (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name            VARCHAR(128) NOT NULL,
    description     TEXT,
    mode            VARCHAR(32) NOT NULL DEFAULT 'pre_call' CHECK (mode IN ('pre_call', 'post_call', 'both')),
    action          VARCHAR(32) NOT NULL DEFAULT 'block' CHECK (action IN ('block', 'log', 'sanitize')),
    rules           JSONB NOT NULL DEFAULT '[]'::jsonb,
    status          VARCHAR(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT guardrails_org_name_key UNIQUE (organization_id, name)
);

CREATE INDEX IF NOT EXISTS guardrails_organization_id_idx ON guardrails (organization_id);

-- ---------------------------------------------------------------------------
-- 12. webhooks
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS webhooks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    url             TEXT NOT NULL,
    secret_key      TEXT NOT NULL,
    events          JSONB NOT NULL DEFAULT '[]'::jsonb,
    status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS webhooks_organization_id_idx ON webhooks (organization_id);

-- ---------------------------------------------------------------------------
-- 13. budgets
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS budgets (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL UNIQUE REFERENCES organizations (id) ON DELETE CASCADE,
    max_budget_usd    NUMERIC(20, 10) NOT NULL CHECK (max_budget_usd >= 0),
    current_spend_usd NUMERIC(20, 10) NOT NULL DEFAULT 0 CHECK (current_spend_usd >= 0),
    alert_threshold   NUMERIC(5, 2) NOT NULL DEFAULT 80.0,
    status            TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    reset_period      TEXT NOT NULL DEFAULT 'monthly' CHECK (reset_period IN ('monthly', 'daily', 'never')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS budgets_organization_id_idx ON budgets (organization_id);

-- ---------------------------------------------------------------------------
-- 14. prompts & prompt_versions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS prompts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name            VARCHAR(128) NOT NULL,
    description     TEXT,
    status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT prompts_org_name_key UNIQUE (organization_id, name)
);

CREATE INDEX IF NOT EXISTS prompts_organization_id_idx ON prompts (organization_id);

CREATE TABLE IF NOT EXISTS prompt_versions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prompt_id   UUID NOT NULL REFERENCES prompts (id) ON DELETE CASCADE,
    version     INTEGER NOT NULL,
    template    TEXT NOT NULL,
    variables   JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by  VARCHAR(255),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT prompt_versions_prompt_version_key UNIQUE (prompt_id, version)
);

CREATE INDEX IF NOT EXISTS prompt_versions_prompt_id_idx ON prompt_versions (prompt_id);

-- ---------------------------------------------------------------------------
-- 15. model_prices
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS model_prices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    model_id        TEXT NOT NULL,
    provider_type   TEXT NOT NULL DEFAULT 'custom',
    input_price     NUMERIC(20, 10) NOT NULL CHECK (input_price >= 0),
    output_price    NUMERIC(20, 10) NOT NULL CHECK (output_price >= 0),
    updated_by      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT model_prices_org_model_key UNIQUE (organization_id, model_id)
);

CREATE INDEX IF NOT EXISTS model_prices_model_id_idx ON model_prices (model_id);
CREATE INDEX IF NOT EXISTS model_prices_org_id_idx   ON model_prices (organization_id);

-- ---------------------------------------------------------------------------
-- 16. admin_events
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS admin_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id  VARCHAR(255),
    actor_role     VARCHAR(50),
    action         VARCHAR(50) NOT NULL,
    resource_type  VARCHAR(100) NOT NULL,
    resource_id    VARCHAR(255),
    detail         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS admin_events_created_at_idx ON admin_events (created_at DESC);
CREATE INDEX IF NOT EXISTS admin_events_actor_idx ON admin_events (actor_user_id);
CREATE INDEX IF NOT EXISTS admin_events_resource_idx ON admin_events (resource_type, resource_id);

-- ---------------------------------------------------------------------------
-- 17. request_audit_logs
-- ---------------------------------------------------------------------------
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

-- ---------------------------------------------------------------------------
-- 18. usage_events
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS usage_events (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id       TEXT        NOT NULL,
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    api_key_id       UUID        REFERENCES api_keys (id) ON DELETE SET NULL,
    application_id   UUID        REFERENCES applications (id) ON DELETE SET NULL,
    user_id          UUID,
    provider_id      UUID        REFERENCES providers (id) ON DELETE SET NULL,
    model_id         UUID        REFERENCES models (id) ON DELETE SET NULL,
    input_tokens     INTEGER     NOT NULL DEFAULT 0 CHECK (input_tokens >= 0),
    output_tokens    INTEGER     NOT NULL DEFAULT 0 CHECK (output_tokens >= 0),
    total_tokens     INTEGER     NOT NULL DEFAULT 0 CHECK (total_tokens >= 0),
    usage_available  BOOLEAN     NOT NULL DEFAULT false,
    estimated_cost   NUMERIC(20, 10),
    currency         TEXT        NOT NULL DEFAULT 'USD',
    latency_ms       INTEGER,
    status           TEXT        NOT NULL,
    error_code       TEXT,
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS usage_events_request_id_idx ON usage_events (request_id);
CREATE INDEX IF NOT EXISTS usage_events_organization_id_idx ON usage_events (organization_id);
CREATE INDEX IF NOT EXISTS usage_events_created_at_idx ON usage_events (created_at DESC);
CREATE INDEX IF NOT EXISTS usage_events_provider_id_idx ON usage_events (provider_id);
CREATE INDEX IF NOT EXISTS usage_events_model_id_idx ON usage_events (model_id);
CREATE INDEX IF NOT EXISTS usage_events_api_key_id_idx ON usage_events (api_key_id);
CREATE INDEX IF NOT EXISTS usage_events_application_id_idx ON usage_events (application_id);
