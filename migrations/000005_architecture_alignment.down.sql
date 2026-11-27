-- +goose Down
DROP INDEX IF EXISTS api_keys_owner_user_id_idx;
ALTER TABLE api_keys DROP COLUMN IF EXISTS owner_user_id;
DROP INDEX IF EXISTS usage_events_user_id_idx;
ALTER TABLE routing_rules DROP CONSTRAINT IF EXISTS routing_rules_strategy_check;
ALTER TABLE routing_rules ADD CONSTRAINT routing_rules_strategy_check
    CHECK (strategy IN ('explicit', 'failover', 'weighted', 'round_robin', 'canary'));
