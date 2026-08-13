package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainModel "github.com/betta-labs/bettagate/internal/domain/model"
)

type ModelRepository struct {
	pool *pgxpool.Pool
}

func NewModelRepository(pool *pgxpool.Pool) *ModelRepository {
	return &ModelRepository{pool: pool}
}

func (r *ModelRepository) Create(ctx context.Context, m *domainModel.Model) error {
	if m == nil || m.OrgID == "" || m.ProviderID == "" || m.ProviderModelID == "" {
		return errors.New("model: invalid model struct")
	}

	capsJSON, err := json.Marshal(m.Capabilities)
	if err != nil {
		capsJSON = []byte("[]")
	}
	metaJSON, err := json.Marshal(m.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}

	query := `
		INSERT INTO models (
			id, organization_id, provider_id, provider_model_id, display_name,
			context_window, capabilities, input_price, output_price, currency, status, metadata, created_at, updated_at
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2::uuid, $3::uuid, $4, $5,
			$6, $7, $8, $9, COALESCE(NULLIF($10, ''), 'USD'), COALESCE(NULLIF($11, ''), 'active'), $12, now(), now()
		) RETURNING id, created_at, updated_at
	`

	err = r.pool.QueryRow(ctx, query,
		m.ID,
		m.OrgID,
		m.ProviderID,
		m.ProviderModelID,
		m.DisplayName,
		m.ContextWindow,
		capsJSON,
		m.InputPrice,
		m.OutputPrice,
		m.Currency,
		m.Status,
		metaJSON,
	).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)

	if err != nil {
		return fmt.Errorf("model: failed to insert model: %w", err)
	}
	return nil
}

func (r *ModelRepository) ListAll(ctx context.Context) ([]*domainModel.Model, error) {
	query := `
		SELECT id, organization_id, provider_id, provider_model_id, display_name,
		       context_window, capabilities, input_price, output_price, currency, status, metadata, created_at, updated_at
		FROM models
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("model: list all failed: %w", err)
	}
	defer rows.Close()

	var models []*domainModel.Model
	for rows.Next() {
		var m domainModel.Model
		var capsJSON, metaJSON []byte

		if err := rows.Scan(
			&m.ID, &m.OrgID, &m.ProviderID, &m.ProviderModelID, &m.DisplayName,
			&m.ContextWindow, &capsJSON, &m.InputPrice, &m.OutputPrice, &m.Currency, &m.Status, &metaJSON,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(capsJSON) > 0 {
			_ = json.Unmarshal(capsJSON, &m.Capabilities)
		}
		if len(metaJSON) > 0 {
			_ = json.Unmarshal(metaJSON, &m.Metadata)
		}
		models = append(models, &m)
	}

	return models, nil
}

func (r *ModelRepository) GetByID(ctx context.Context, id string) (*domainModel.Model, error) {
	query := `
		SELECT id, organization_id, provider_id, provider_model_id, display_name,
		       context_window, capabilities, input_price, output_price, currency, status, metadata, created_at, updated_at
		FROM models
		WHERE (id::text = $1 OR provider_model_id = $1)
		LIMIT 1
	`

	var m domainModel.Model
	var capsJSON, metaJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.OrgID, &m.ProviderID, &m.ProviderModelID, &m.DisplayName,
		&m.ContextWindow, &capsJSON, &m.InputPrice, &m.OutputPrice, &m.Currency, &m.Status, &metaJSON,
		&m.CreatedAt, &m.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("model: model not found")
		}
		return nil, fmt.Errorf("model: query by id failed: %w", err)
	}

	if len(capsJSON) > 0 {
		_ = json.Unmarshal(capsJSON, &m.Capabilities)
	}
	if len(metaJSON) > 0 {
		_ = json.Unmarshal(metaJSON, &m.Metadata)
	}

	return &m, nil
}

func (r *ModelRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM models WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
