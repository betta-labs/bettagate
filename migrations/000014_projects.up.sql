-- +goose Up
-- Team-level attribution: projects (TokenHub-style) scoped to an organization;
-- API keys may belong to a project for per-project cost attribution.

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

CREATE INDEX projects_organization_id_idx ON projects (organization_id);

ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS project_id UUID REFERENCES projects (id) ON DELETE SET NULL;
CREATE INDEX api_keys_project_id_idx ON api_keys (project_id);
