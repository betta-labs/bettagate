-- +goose Down
DROP TRIGGER IF EXISTS guardrail_rules_notify ON guardrail_rules;
DROP FUNCTION IF EXISTS bettagate_notify_guardrail();
