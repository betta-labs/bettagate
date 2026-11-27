-- +goose Up
-- Real-time PostgreSQL LISTEN/NOTIFY trigger for multi-replica guardrail rule sync.

CREATE OR REPLACE FUNCTION bettagate_notify_guardrail() RETURNS trigger AS $$
DECLARE
    payload json;
BEGIN
    payload := json_build_object(
        'rule_id', COALESCE(NEW.id::text, OLD.id::text),
        'org_id',  COALESCE(NEW.organization_id::text, OLD.organization_id::text)
    );
    PERFORM pg_notify('bettagate_guardrail_changed', payload::text);
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS guardrail_rules_notify ON guardrail_rules;
CREATE TRIGGER guardrail_rules_notify
AFTER INSERT OR UPDATE OR DELETE ON guardrail_rules
FOR EACH ROW EXECUTE FUNCTION bettagate_notify_guardrail();
