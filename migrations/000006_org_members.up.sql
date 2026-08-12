-- +goose Up
-- Organization membership: which users may operate on which organizations.
-- Role is org-scoped ('member' or 'admin'); users with global_role='admin' are
-- platform admins and bypass org scoping (see admin_auth middleware).

CREATE TABLE IF NOT EXISTS user_organizations (
    user_id          UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    organization_id  UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    role             TEXT NOT NULL DEFAULT 'member'
                       CHECK (role IN ('member', 'admin')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, organization_id)
);

CREATE INDEX user_organizations_user_id_idx ON user_organizations (user_id);
CREATE INDEX user_organizations_organization_id_idx ON user_organizations (organization_id);

-- Backfill: existing users become members of the default organization.
INSERT INTO user_organizations (user_id, organization_id)
SELECT id, '00000000-0000-0000-0000-000000000001'::uuid FROM users
ON CONFLICT DO NOTHING;
