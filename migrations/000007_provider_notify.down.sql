-- +goose Down
DROP TRIGGER IF EXISTS provider_credentials_notify ON provider_credentials;
DROP TRIGGER IF EXISTS providers_notify ON providers;
DROP FUNCTION IF EXISTS bettagate_notify_provider();
