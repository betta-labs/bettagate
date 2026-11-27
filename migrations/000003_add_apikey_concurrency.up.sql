-- +goose Up
-- P0-1: per-key concurrency cap (TokenHub-style project key governance).
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS max_concurrency INTEGER
    CHECK (max_concurrency IS NULL OR max_concurrency > 0);
