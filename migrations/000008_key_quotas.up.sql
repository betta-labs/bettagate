-- +goose Up
-- Fine-grained FinOps: per-API-key and per-application monthly budget limits
-- (checked by QuotaMiddleware before the org-level budget).

ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS monthly_budget_usd NUMERIC(20, 10);
ALTER TABLE applications ADD COLUMN IF NOT EXISTS monthly_budget_usd NUMERIC(20, 10);
