-- +goose Up
-- BettaGate v0.1 initial schema (aligned with docs/domain-model.md)

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ---------------------------------------------------------------------------
-- organization
-- ---------------------------------------------------------------------------
CREATE TABLE organizations (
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
-- application
-- ---------------------------------------------------------------------------
CREATE TABLE applications (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name             TEXT        NOT NULL,
    type             TEXT,
    description      TEXT,
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled')),
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX applications_organization_id_idx ON applications (organization_id);

-- ---------------------------------------------------------------------------
-- api_keys (plaintext never stored)
-- ---------------------------------------------------------------------------
CREATE TABLE api_keys (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    application_id   UUID        REFERENCES applications (id) ON DELETE SET NULL,
    name             TEXT        NOT NULL,
    key_prefix       TEXT        NOT NULL DEFAULT 'sk-betta-live-',
    key_hash         TEXT        NOT NULL,
    masked_key       TEXT        NOT NULL DEFAULT '',
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'revoked', 'disabled')),
    last_used_at     TIMESTAMPTZ,
    expires_at       TIMESTAMPTZ,
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT api_keys_key_hash_key UNIQUE (key_hash)
);

CREATE INDEX api_keys_organization_id_idx ON api_keys (organization_id);
CREATE INDEX api_keys_application_id_idx ON api_keys (application_id);
CREATE INDEX api_keys_status_idx ON api_keys (status);

-- ---------------------------------------------------------------------------
-- providers
-- ---------------------------------------------------------------------------
CREATE TABLE providers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name             TEXT        NOT NULL,
    type             TEXT        NOT NULL
                       CHECK (type IN ('openai', 'anthropic', 'gemini', 'openai-compatible')),
    base_url         TEXT        NOT NULL,
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled', 'unhealthy')),
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT providers_org_name_key UNIQUE (organization_id, name)
);

CREATE INDEX providers_organization_id_idx ON providers (organization_id);
CREATE INDEX providers_status_idx ON providers (status);

-- ---------------------------------------------------------------------------
-- provider_credentials (secrets isolated; app-layer encryption)
-- ---------------------------------------------------------------------------
CREATE TABLE provider_credentials (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id       UUID        NOT NULL REFERENCES providers (id) ON DELETE CASCADE,
    credential_type   TEXT        NOT NULL DEFAULT 'api_key'
                        CHECK (credential_type IN ('api_key')),
    encrypted_secret  BYTEA       NOT NULL,
    status            TEXT        NOT NULL DEFAULT 'active'
                        CHECK (status IN ('active', 'disabled')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX provider_credentials_provider_id_idx ON provider_credentials (provider_id);

-- ---------------------------------------------------------------------------
-- models (registry)
-- ---------------------------------------------------------------------------
CREATE TABLE models (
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

CREATE INDEX models_organization_id_idx ON models (organization_id);
CREATE INDEX models_provider_id_idx ON models (provider_id);
CREATE INDEX models_status_idx ON models (status);

-- ---------------------------------------------------------------------------
-- routing_rules
-- ---------------------------------------------------------------------------
CREATE TABLE routing_rules (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name             TEXT,
    match_model      TEXT        NOT NULL,
    strategy         TEXT        NOT NULL DEFAULT 'explicit'
                       CHECK (strategy IN ('explicit', 'failover')),
    targets          JSONB       NOT NULL DEFAULT '[]'::jsonb,
    status           TEXT        NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled')),
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX routing_rules_organization_id_idx ON routing_rules (organization_id);
CREATE INDEX routing_rules_match_model_idx ON routing_rules (organization_id, match_model);
CREATE INDEX routing_rules_status_idx ON routing_rules (status);

-- ---------------------------------------------------------------------------
-- usage_events (append-oriented; foundation for analytics)
-- ---------------------------------------------------------------------------
CREATE TABLE usage_events (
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

CREATE INDEX usage_events_request_id_idx ON usage_events (request_id);
CREATE INDEX usage_events_organization_id_idx ON usage_events (organization_id);
CREATE INDEX usage_events_created_at_idx ON usage_events (created_at DESC);
CREATE INDEX usage_events_provider_id_idx ON usage_events (provider_id);
CREATE INDEX usage_events_model_id_idx ON usage_events (model_id);
CREATE INDEX usage_events_api_key_id_idx ON usage_events (api_key_id);
CREATE INDEX usage_events_application_id_idx ON usage_events (application_id);
