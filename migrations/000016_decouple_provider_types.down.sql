-- +goose Down
-- Re-add standard check constraint (non-destructive for existing entries).
ALTER TABLE providers ADD CONSTRAINT providers_type_check CHECK (type IS NOT NULL AND type <> '');
