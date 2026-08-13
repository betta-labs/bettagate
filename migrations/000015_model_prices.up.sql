-- +goose Up
-- Model prices for cost attribution & custom price overrides per organization / model.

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
