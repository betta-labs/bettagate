-- +goose Up
-- Admin audit trail: who changed what on the control plane.

CREATE TABLE IF NOT EXISTS admin_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id  VARCHAR(255),
    actor_role     VARCHAR(50),
    action         VARCHAR(50) NOT NULL,
    resource_type  VARCHAR(100) NOT NULL,
    resource_id    VARCHAR(255),
    detail         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX admin_events_created_at_idx ON admin_events (created_at DESC);
CREATE INDEX admin_events_actor_idx ON admin_events (actor_user_id);
CREATE INDEX admin_events_resource_idx ON admin_events (resource_type, resource_id);
