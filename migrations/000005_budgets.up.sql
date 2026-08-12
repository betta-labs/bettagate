-- +goose Up
-- Budget: monthly financial guardrail per organization (soft warning + hard block).

CREATE TABLE IF NOT EXISTS budgets (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    monthly_limit_usd NUMERIC(20, 10) NOT NULL CHECK (monthly_limit_usd > 0),
    soft_ratio       NUMERIC(4, 3) NOT NULL DEFAULT 0.80
                       CHECK (soft_ratio > 0 AND soft_ratio <= 1),
    status           TEXT NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'disabled')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT budgets_organization_id_key UNIQUE (organization_id)
);

CREATE INDEX budgets_organization_id_idx ON budgets (organization_id);
