package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainModelPrice "github.com/betta-labs/bettagate/internal/domain/modelprice"
)

type ModelPriceRepository struct {
	pool *pgxpool.Pool
}

func NewModelPriceRepository(pool *pgxpool.Pool) *ModelPriceRepository {
	return &ModelPriceRepository{pool: pool}
}

// GetPriceResolvingOrg looks up price for (orgID, modelID). It first checks org-specific
// override, then falls back to global override (NULL organization_id).
func (r *ModelPriceRepository) GetPriceResolvingOrg(ctx context.Context, orgID, modelID string) (inputPrice, outputPrice float64, found bool, err error) {
	if r == nil || r.pool == nil || modelID == "" {
		return 0, 0, false, nil
	}

	query := `
		SELECT input_price, output_price
		FROM model_prices
		WHERE (organization_id = NULLIF($1, '')::uuid OR organization_id IS NULL)
		  AND model_id = $2
		ORDER BY organization_id IS NOT NULL DESC
		LIMIT 1
	`
	var inp, out float64
	err = r.pool.QueryRow(ctx, query, orgID, modelID).Scan(&inp, &out)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return 0, 0, false, nil
		}
		return 0, 0, false, fmt.Errorf("modelprice: query failed: %w", err)
	}
	return inp, out, true, nil
}

// Upsert inserts or updates a model price override for an organization (or global if orgID is empty).
func (r *ModelPriceRepository) Upsert(ctx context.Context, mp *domainModelPrice.ModelPrice) (*domainModelPrice.ModelPrice, error) {
	if mp == nil || mp.ModelID == "" {
		return nil, errors.New("modelprice: model_id is required")
	}
	if mp.InputPrice < 0 || mp.OutputPrice < 0 {
		return nil, errors.New("modelprice: prices cannot be negative")
	}

	query := `
		INSERT INTO model_prices (organization_id, model_id, provider_type, input_price, output_price, updated_by, created_at, updated_at)
		VALUES (NULLIF($1, '')::uuid, $2, COALESCE(NULLIF($3, ''), 'custom'), $4, $5, $6, now(), now())
		ON CONFLICT (organization_id, model_id) DO UPDATE SET
			provider_type = EXCLUDED.provider_type,
			input_price   = EXCLUDED.input_price,
			output_price  = EXCLUDED.output_price,
			updated_by    = EXCLUDED.updated_by,
			updated_at    = now()
		RETURNING id, COALESCE(organization_id::text, ''), model_id, provider_type, input_price, output_price, COALESCE(updated_by, ''), created_at, updated_at
	`
	var res domainModelPrice.ModelPrice
	err := r.pool.QueryRow(ctx, query, mp.OrgID, mp.ModelID, mp.ProviderType, mp.InputPrice, mp.OutputPrice, mp.UpdatedBy).Scan(
		&res.ID, &res.OrgID, &res.ModelID, &res.ProviderType, &res.InputPrice, &res.OutputPrice, &res.UpdatedBy, &res.CreatedAt, &res.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("modelprice: upsert failed: %w", err)
	}
	return &res, nil
}

// ListByOrg returns all configured model price overrides for an org and global.
func (r *ModelPriceRepository) ListByOrg(ctx context.Context, orgID string) ([]*domainModelPrice.ModelPrice, error) {
	if r == nil || r.pool == nil {
		return []*domainModelPrice.ModelPrice{}, nil
	}

	query := `
		SELECT id, COALESCE(organization_id::text, ''), model_id, provider_type, input_price, output_price, COALESCE(updated_by, ''), created_at, updated_at
		FROM model_prices
		WHERE (organization_id = NULLIF($1, '')::uuid OR organization_id IS NULL)
		ORDER BY model_id ASC
	`
	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("modelprice: list by org failed: %w", err)
	}
	defer rows.Close()

	var list []*domainModelPrice.ModelPrice
	for rows.Next() {
		var mp domainModelPrice.ModelPrice
		if err := rows.Scan(&mp.ID, &mp.OrgID, &mp.ModelID, &mp.ProviderType, &mp.InputPrice, &mp.OutputPrice, &mp.UpdatedBy, &mp.CreatedAt, &mp.UpdatedAt); err != nil {
			return nil, fmt.Errorf("modelprice: scan failed: %w", err)
		}
		list = append(list, &mp)
	}
	return list, nil
}

// Delete removes a specific model price override.
func (r *ModelPriceRepository) Delete(ctx context.Context, orgID, modelID string) error {
	if r == nil || r.pool == nil || modelID == "" {
		return errors.New("modelprice: model_id is required")
	}

	query := `DELETE FROM model_prices WHERE (organization_id = NULLIF($1, '')::uuid OR ($1 = '' AND organization_id IS NULL)) AND model_id = $2`
	if _, err := r.pool.Exec(ctx, query, orgID, modelID); err != nil {
		return fmt.Errorf("modelprice: delete failed: %w", err)
	}
	return nil
}
