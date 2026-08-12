-- +goose Up
-- Extend routing strategies: weighted / round_robin / canary enable weighted
-- distribution and conditional (canary) traffic splits.

ALTER TABLE routing_rules DROP CONSTRAINT IF EXISTS routing_rules_strategy_check;
ALTER TABLE routing_rules
    ADD CONSTRAINT routing_rules_strategy_check
    CHECK (strategy IN ('explicit', 'failover', 'weighted', 'round_robin', 'canary'));
