package postgres

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainProvider "github.com/betta-labs/bettagate/internal/domain/provider"
	"github.com/betta-labs/bettagate/pkg/crypto"
)

type ProviderRepository struct {
	pool         *pgxpool.Pool
	masterSecret string
}

const defaultMasterSecret = "bettagate-default-master-secret-32bytes"

func NewProviderRepository(pool *pgxpool.Pool, masterSecret string) *ProviderRepository {
	if masterSecret == "" {
		masterSecret = defaultMasterSecret
	}
	return &ProviderRepository{
		pool:         pool,
		masterSecret: masterSecret,
	}
}

func (r *ProviderRepository) Create(ctx context.Context, p *domainProvider.Provider) error {
	if p == nil || p.OrgID == "" || p.Name == "" {
		return errors.New("provider: invalid provider struct")
	}

	metadataJSON, err := json.Marshal(p.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO providers (
			id, organization_id, name, type, base_url, status, metadata, created_at, updated_at
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6, $7, now(), now()
		) RETURNING id, created_at, updated_at
	`

	err = r.pool.QueryRow(ctx, query,
		p.ID,
		p.OrgID,
		p.Name,
		p.Type,
		p.BaseURL,
		p.Status,
		metadataJSON,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return fmt.Errorf("provider: failed to insert provider: %w", err)
	}
	return nil
}

func (r *ProviderRepository) SaveCredential(ctx context.Context, providerID string, rawAPIKey string) error {
	if providerID == "" || rawAPIKey == "" {
		return errors.New("provider: providerID and rawAPIKey are required")
	}

	ciphertextHex, err := crypto.Encrypt([]byte(rawAPIKey), r.masterSecret)
	if err != nil {
		return fmt.Errorf("provider: failed to encrypt API key credential: %w", err)
	}

	encryptedBytes, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return fmt.Errorf("provider: failed to decode ciphertext hex: %w", err)
	}

	query := `
		INSERT INTO provider_credentials (
			provider_id, credential_type, encrypted_secret, status, created_at, updated_at
		) VALUES (
			$1::uuid, 'api_key', $2, 'active', now(), now()
		)
		ON CONFLICT (provider_id) DO UPDATE SET
			encrypted_secret = EXCLUDED.encrypted_secret,
			updated_at = now()
	`

	_, err = r.pool.Exec(ctx, query, providerID, encryptedBytes)
	if err != nil {
		return fmt.Errorf("provider: failed to save provider credential: %w", err)
	}
	return nil
}

func (r *ProviderRepository) GetDecryptedAPIKey(ctx context.Context, providerID string) (string, error) {
	query := `
		SELECT encrypted_secret
		FROM provider_credentials
		WHERE provider_id = $1::uuid AND status = 'active'
	`

	var encryptedBytes []byte
	err := r.pool.QueryRow(ctx, query, providerID).Scan(&encryptedBytes)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("provider: active credential not found")
		}
		return "", fmt.Errorf("provider: failed to query credential: %w", err)
	}

	ciphertextHex := hex.EncodeToString(encryptedBytes)
	decryptedBytes, err := crypto.Decrypt(ciphertextHex, r.masterSecret)
	if err != nil {
		return "", fmt.Errorf("provider: failed to decrypt credential: %w", err)
	}

	return string(decryptedBytes), nil
}

func (r *ProviderRepository) GetByID(ctx context.Context, id string) (*domainProvider.Provider, error) {
	query := `
		SELECT p.id, p.organization_id, p.name, p.type, p.base_url, p.status, p.metadata, p.created_at, p.updated_at,
		       EXISTS(SELECT 1 FROM provider_credentials pc WHERE pc.provider_id = p.id) AS has_api_key
		FROM providers p
		WHERE p.id = $1::uuid
	`

	var p domainProvider.Provider
	var metadataJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.OrgID,
		&p.Name,
		&p.Type,
		&p.BaseURL,
		&p.Status,
		&metadataJSON,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.HasAPIKey,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("provider: provider not found")
		}
		return nil, fmt.Errorf("provider: query by id failed: %w", err)
	}

	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &p.Metadata)
	}

	return &p, nil
}

func (r *ProviderRepository) ListByOrgID(ctx context.Context, orgID string) ([]*domainProvider.Provider, error) {
	query := `
		SELECT p.id, p.organization_id, p.name, p.type, p.base_url, p.status, p.metadata, p.created_at, p.updated_at,
		       EXISTS(SELECT 1 FROM provider_credentials pc WHERE pc.provider_id = p.id) AS has_api_key
		FROM providers p
		WHERE p.organization_id = $1::uuid
		ORDER BY p.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("provider: list by org failed: %w", err)
	}
	defer rows.Close()

	var providers []*domainProvider.Provider
	for rows.Next() {
		var p domainProvider.Provider
		var metadataJSON []byte

		if err := rows.Scan(
			&p.ID,
			&p.OrgID,
			&p.Name,
			&p.Type,
			&p.BaseURL,
			&p.Status,
			&metadataJSON,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.HasAPIKey,
		); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &p.Metadata)
		}
		providers = append(providers, &p)
	}

	return providers, nil
}

func (r *ProviderRepository) ListAll(ctx context.Context) ([]*domainProvider.Provider, error) {
	query := `
		SELECT p.id, p.organization_id, p.name, p.type, p.base_url, p.status, p.metadata, p.created_at, p.updated_at,
		       EXISTS(SELECT 1 FROM provider_credentials pc WHERE pc.provider_id = p.id) AS has_api_key
		FROM providers p
		ORDER BY p.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("provider: list all failed: %w", err)
	}
	defer rows.Close()

	var providers []*domainProvider.Provider
	for rows.Next() {
		var p domainProvider.Provider
		var metadataJSON []byte

		if err := rows.Scan(
			&p.ID,
			&p.OrgID,
			&p.Name,
			&p.Type,
			&p.BaseURL,
			&p.Status,
			&metadataJSON,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.HasAPIKey,
		); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &p.Metadata)
		}
		providers = append(providers, &p)
	}

	return providers, nil
}

func (r *ProviderRepository) Update(ctx context.Context, p *domainProvider.Provider) error {
	metadataJSON, _ := json.Marshal(p.Metadata)

	query := `
		UPDATE providers
		SET name = $2, type = $3, base_url = $4, status = $5, metadata = $6, updated_at = now()
		WHERE id = $1::uuid
	`
	_, err := r.pool.Exec(ctx, query, p.ID, p.Name, p.Type, p.BaseURL, p.Status, metadataJSON)
	return err
}

func (r *ProviderRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM providers WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
