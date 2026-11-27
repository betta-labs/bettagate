-- Remove governance fields from api_keys table
ALTER TABLE api_keys DROP COLUMN IF EXISTS rpm_limit;
ALTER TABLE api_keys DROP COLUMN IF EXISTS tpm_limit;
ALTER TABLE api_keys DROP COLUMN IF EXISTS allowed_models;
ALTER TABLE api_keys DROP COLUMN IF EXISTS denied_models;
ALTER TABLE api_keys DROP COLUMN IF EXISTS max_concurrency;

DROP INDEX IF EXISTS api_keys_project_id_idx;
