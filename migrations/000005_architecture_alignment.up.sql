-- +goose Up
-- Align database schema constraints & indexes with unified gateway architecture.

-- 1. Allow 'least_latency' routing strategy in routing_rules
ALTER TABLE routing_rules DROP CONSTRAINT IF EXISTS routing_rules_strategy_check;
ALTER TABLE routing_rules ADD CONSTRAINT routing_rules_strategy_check
    CHECK (strategy IN ('explicit', 'failover', 'weighted', 'round_robin', 'canary', 'least_latency'));

-- 2. Index usage_events(user_id) for employee/user attribution rollups
CREATE INDEX IF NOT EXISTS usage_events_user_id_idx ON usage_events (user_id) WHERE user_id IS NOT NULL;

-- 3. Optional owner_user_id on api_keys for personal/employee virtual keys
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS owner_user_id UUID REFERENCES users(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS api_keys_owner_user_id_idx ON api_keys (owner_user_id) WHERE owner_user_id IS NOT NULL;
