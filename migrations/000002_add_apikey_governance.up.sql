-- Add governance fields to api_keys table
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS rpm_limit INTEGER;
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS tpm_limit INTEGER;
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS allowed_models TEXT[] DEFAULT '{}';
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS denied_models TEXT[] DEFAULT '{}';
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS max_concurrency INTEGER;

-- Add index for project_id if it doesn't exist
CREATE INDEX IF NOT EXISTS api_keys_project_id_idx ON api_keys (project_id);
