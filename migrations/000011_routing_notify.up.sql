-- +goose Up
-- Broadcast routing rule changes to all gateway replicas via LISTEN/NOTIFY.

CREATE OR REPLACE FUNCTION bettagate_notify_routing() RETURNS trigger AS $$
DECLARE
    payload json;
BEGIN
    payload := json_build_object(
        'rule_id',  COALESCE(NEW.id::text, OLD.id::text),
        'org_id',   COALESCE(NEW.organization_id::text, OLD.organization_id::text),
        'match_model', COALESCE(NEW.match_model, OLD.match_model)
    );
    PERFORM pg_notify('bettagate_routing_changed', payload::text);
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS routing_rules_notify ON routing_rules;
CREATE TRIGGER routing_rules_notify
AFTER INSERT OR UPDATE OR DELETE ON routing_rules
FOR EACH ROW EXECUTE FUNCTION bettagate_notify_routing();
