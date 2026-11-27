package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/betta-labs/bettagate/internal/domain/apikey"
)

type APIKeyRepository struct {
	pool *pgxpool.Pool
}

func NewAPIKeyRepository(pool *pgxpool.Pool) *APIKeyRepository {
	return &APIKeyRepository{pool: pool}
}

func (r *APIKeyRepository) Create(ctx context.Context, key *apikey.APIKey) error {
	if key == nil || key.OrgID == "" || key.KeyHash == "" {
		return fmt.Errorf("apikey: invalid key struct")
	}

	metadataJSON, err := json.Marshal(key.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO api_keys (
			id, organization_id, application_id, project_id, name, key_prefix, key_hash, masked_key, status, expires_at, monthly_budget_usd,
			rpm_limit, tpm_limit, max_concurrency, allowed_models, denied_models, metadata, created_at
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17, COALESCE(NULLIF($18, '0001-01-01T00:00:00Z'::timestamptz), now())
		) RETURNING id, created_at
	`

	err = r.pool.QueryRow(ctx, query,
		key.ID,
		key.OrgID,
		key.AppID,
		key.ProjectID,
		key.Name,
		key.KeyPrefix,
		key.KeyHash,
		key.MaskedKey,
		key.Status,
		key.ExpiresAt,
		key.MonthlyBudgetUSD,
		key.RPMLimit,
		key.TPMLimit,
		key.MaxConcurrency,
		key.AllowedModels,
		key.DeniedModels,
		metadataJSON,
		key.CreatedAt,
	).Scan(&key.ID, &key.CreatedAt)

	if err != nil {
		return fmt.Errorf("apikey: failed to insert key: %w", err)
	}
	return nil
}

func (r *APIKeyRepository) GetByHash(ctx context.Context, hash string) (*apikey.APIKey, error) {
	if hash == "" {
		return nil, errors.New("apikey: empty hash")
	}

	query := `
		SELECT id, organization_id, application_id, project_id, name, key_prefix, key_hash, masked_key, status, last_used_at, expires_at, monthly_budget_usd, 
		       rpm_limit, tpm_limit, max_concurrency, allowed_models, denied_models, metadata, created_at
		FROM api_keys
		WHERE key_hash = $1
	`

	var key apikey.APIKey
	var metadataJSON []byte

	err := r.pool.QueryRow(ctx, query, hash).Scan(
		&key.ID,
		&key.OrgID,
		&key.AppID,
		&key.ProjectID,
		&key.Name,
		&key.KeyPrefix,
		&key.KeyHash,
		&key.MaskedKey,
		&key.Status,
		&key.LastUsedAt,
		&key.ExpiresAt,
		&key.MonthlyBudgetUSD,
		&key.RPMLimit,
		&key.TPMLimit,
		&key.MaxConcurrency,
		&key.AllowedModels,
		&key.DeniedModels,
		&metadataJSON,
		&key.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("apikey: key not found")
		}
		return nil, fmt.Errorf("apikey: query by hash failed: %w", err)
	}

	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &key.Metadata)
	}

	return &key, nil
}

func (r *APIKeyRepository) GetByID(ctx context.Context, id string) (*apikey.APIKey, error) {
	query := `
		SELECT id, organization_id, application_id, project_id, name, key_prefix, key_hash, masked_key, status, last_used_at, expires_at, monthly_budget_usd, 
		       rpm_limit, tpm_limit, max_concurrency, allowed_models, denied_models, metadata, created_at
		FROM api_keys
		WHERE id = $1::uuid
	`

	var key apikey.APIKey
	var metadataJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&key.ID,
		&key.OrgID,
		&key.AppID,
		&key.ProjectID,
		&key.Name,
		&key.KeyPrefix,
		&key.KeyHash,
		&key.MaskedKey,
		&key.Status,
		&key.LastUsedAt,
		&key.ExpiresAt,
		&key.MonthlyBudgetUSD,
		&key.RPMLimit,
		&key.TPMLimit,
		&key.MaxConcurrency,
		&key.AllowedModels,
		&key.DeniedModels,
		&metadataJSON,
		&key.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("apikey: key not found")
		}
		return nil, fmt.Errorf("apikey: query by id failed: %w", err)
	}

	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &key.Metadata)
	}

	return &key, nil
}

func (r *APIKeyRepository) ListByOrgID(ctx context.Context, orgID string) ([]*apikey.APIKey, error) {
	query := `
		SELECT id, organization_id, application_id, project_id, name, key_prefix, key_hash, masked_key, status, last_used_at, expires_at, monthly_budget_usd, 
		       rpm_limit, tpm_limit, max_concurrency, allowed_models, denied_models, metadata, created_at
		FROM api_keys
		WHERE organization_id = $1::uuid
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("apikey: list by org failed: %w", err)
	}
	defer rows.Close()

	var keys []*apikey.APIKey
	for rows.Next() {
		var key apikey.APIKey
		var metadataJSON []byte

		if err := rows.Scan(
			&key.ID,
			&key.OrgID,
			&key.AppID,
			&key.ProjectID,
			&key.Name,
			&key.KeyPrefix,
			&key.KeyHash,
			&key.MaskedKey,
			&key.Status,
			&key.LastUsedAt,
			&key.ExpiresAt,
			&key.MonthlyBudgetUSD,
			&key.RPMLimit,
			&key.TPMLimit,
			&key.MaxConcurrency,
			&key.AllowedModels,
			&key.DeniedModels,
			&metadataJSON,
			&key.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &key.Metadata)
		}
		keys = append(keys, &key)
	}

	return keys, nil
}

func (r *APIKeyRepository) ListAll(ctx context.Context) ([]*apikey.APIKey, error) {
	query := `
		SELECT id, organization_id, application_id, project_id, name, key_prefix, key_hash, masked_key, status, last_used_at, expires_at, monthly_budget_usd, 
		       rpm_limit, tpm_limit, max_concurrency, allowed_models, denied_models, metadata, created_at
		FROM api_keys
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("apikey: list all failed: %w", err)
	}
	defer rows.Close()

	var keys []*apikey.APIKey
	for rows.Next() {
		var key apikey.APIKey
		var metadataJSON []byte

		if err := rows.Scan(
			&key.ID,
			&key.OrgID,
			&key.AppID,
			&key.ProjectID,
			&key.Name,
			&key.KeyPrefix,
			&key.KeyHash,
			&key.MaskedKey,
			&key.Status,
			&key.LastUsedAt,
			&key.ExpiresAt,
			&key.MonthlyBudgetUSD,
			&key.RPMLimit,
			&key.TPMLimit,
			&key.MaxConcurrency,
			&key.AllowedModels,
			&key.DeniedModels,
			&metadataJSON,
			&key.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &key.Metadata)
		}
		keys = append(keys, &key)
	}

	return keys, nil
}

func (r *APIKeyRepository) Revoke(ctx context.Context, id string) error {
	query := `UPDATE api_keys SET status = 'revoked' WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("apikey: revoke failed: %w", err)
	}
	return nil
}

// Update updates a key's name and monthly budget limit.
func (r *APIKeyRepository) Update(ctx context.Context, key *apikey.APIKey) error {
	if key == nil || key.ID == "" {
		return errors.New("apikey: id is required")
	}
	query := `
		UPDATE api_keys SET
			name = COALESCE(NULLIF($2, ''), name),
			monthly_budget_usd = COALESCE($3, monthly_budget_usd),
			project_id = COALESCE($4, project_id),
			application_id = COALESCE($5::uuid, application_id),
			rpm_limit = COALESCE($6, rpm_limit),
			tpm_limit = COALESCE($7, tpm_limit),
			max_concurrency = COALESCE($8, max_concurrency),
			allowed_models = COALESCE($9, allowed_models),
			denied_models = COALESCE($10, denied_models)
		WHERE id = $1::uuid
	`
	if _, err := r.pool.Exec(ctx, query, key.ID, key.Name, key.MonthlyBudgetUSD, key.ProjectID, key.AppID, key.RPMLimit, key.TPMLimit, key.MaxConcurrency, key.AllowedModels, key.DeniedModels); err != nil {
		return fmt.Errorf("apikey: update failed: %w", err)
	}
	return nil
}

func (r *APIKeyRepository) TouchLastUsed(ctx context.Context, id string, lastUsedAt time.Time) error {
	query := `UPDATE api_keys SET last_used_at = $2 WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id, lastUsedAt)
	return err
}
