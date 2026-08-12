-- +goose Down
DROP TABLE IF EXISTS usage_events;
DROP TABLE IF EXISTS routing_rules;
DROP TABLE IF EXISTS models;
DROP TABLE IF EXISTS provider_credentials;
DROP TABLE IF EXISTS providers;
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS applications;
DROP TABLE IF EXISTS organizations;
