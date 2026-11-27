-- +goose Up
-- Real-time PostgreSQL LISTEN/NOTIFY trigger for multi-replica provider & credential cache invalidation.

CREATE OR REPLACE FUNCTION bettagate_notify_provider() RETURNS trigger AS $$
DECLARE
    prov_id text;
BEGIN
    IF TG_TABLE_NAME = 'provider_credentials' THEN
        prov_id := COALESCE(NEW.provider_id::text, OLD.provider_id::text);
    ELSE
        prov_id := COALESCE(NEW.id::text, OLD.id::text);
    END IF;
    PERFORM pg_notify('bettagate_provider_changed', json_build_object('provider_id', prov_id)::text);
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS providers_notify ON providers;
CREATE TRIGGER providers_notify
AFTER INSERT OR UPDATE OR DELETE ON providers
FOR EACH ROW EXECUTE FUNCTION bettagate_notify_provider();

DROP TRIGGER IF EXISTS provider_credentials_notify ON provider_credentials;
CREATE TRIGGER provider_credentials_notify
AFTER INSERT OR UPDATE OR DELETE ON provider_credentials
FOR EACH ROW EXECUTE FUNCTION bettagate_notify_provider();
