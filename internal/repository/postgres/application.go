package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainApp "github.com/betta-labs/bettagate/internal/domain/application"
)

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(pool *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{pool: pool}
}

const appColumns = `id, organization_id, name, type, description, status, monthly_budget_usd, metadata, created_at, updated_at`

func scanApplication(row pgx.Row) (*domainApp.Application, error) {
	var app domainApp.Application
	var metaJSON []byte
	if err := row.Scan(
		&app.ID, &app.OrgID, &app.Name, &app.Type, &app.Description, &app.Status, &app.MonthlyBudgetUSD, &metaJSON, &app.CreatedAt, &app.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if len(metaJSON) > 0 {
		_ = json.Unmarshal(metaJSON, &app.Metadata)
	}
	return &app, nil
}

func (r *ApplicationRepository) Create(ctx context.Context, app *domainApp.Application) error {
	if app == nil || app.Name == "" || app.OrgID == "" {
		return errors.New("application: name and organization_id are required")
	}
	metaJSON, err := json.Marshal(app.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}
	query := `
		INSERT INTO applications (id, organization_id, name, type, description, status, monthly_budget_usd, metadata, created_at, updated_at)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2::uuid, $3, $4, $5,
		        COALESCE(NULLIF($6, ''), 'active'), $7, $8, now(), now())
		RETURNING ` + appColumns
	created, err := scanApplication(r.pool.QueryRow(ctx, query,
		app.ID, app.OrgID, app.Name, app.Type, app.Description, app.Status, app.MonthlyBudgetUSD, metaJSON))
	if err != nil {
		return fmt.Errorf("application: create failed: %w", err)
	}
	*app = *created
	return nil
}

func (r *ApplicationRepository) GetByID(ctx context.Context, id string) (*domainApp.Application, error) {
	if id == "" {
		return nil, errors.New("application: empty id")
	}
	query := `SELECT ` + appColumns + ` FROM applications WHERE id = $1::uuid`
	app, err := scanApplication(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("application: get by id failed: %w", err)
	}
	return app, nil
}

func (r *ApplicationRepository) ListByOrgID(ctx context.Context, orgID string) ([]*domainApp.Application, error) {
	query := `SELECT ` + appColumns + ` FROM applications WHERE organization_id = $1::uuid ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("application: list by org failed: %w", err)
	}
	defer rows.Close()
	return scanApplications(rows)
}

func (r *ApplicationRepository) ListAll(ctx context.Context) ([]*domainApp.Application, error) {
	query := `SELECT ` + appColumns + ` FROM applications ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("application: list all failed: %w", err)
	}
	defer rows.Close()
	return scanApplications(rows)
}

func scanApplications(rows pgx.Rows) ([]*domainApp.Application, error) {
	var apps []*domainApp.Application
	for rows.Next() {
		app, err := scanApplication(rows)
		if err != nil {
			return nil, fmt.Errorf("application: scan failed: %w", err)
		}
		apps = append(apps, app)
	}
	return apps, nil
}

func (r *ApplicationRepository) Update(ctx context.Context, app *domainApp.Application) error {
	if app == nil || app.ID == "" {
		return errors.New("application: id is required")
	}
	metaJSON, err := json.Marshal(app.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}
	query := `
		UPDATE applications SET
			name = COALESCE(NULLIF($2, ''), name),
			type = COALESCE($3, type),
			description = COALESCE($4, description),
			status = COALESCE(NULLIF($5, ''), status),
			monthly_budget_usd = COALESCE($6, monthly_budget_usd),
			metadata = $7,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING ` + appColumns
	updated, err := scanApplication(r.pool.QueryRow(ctx, query,
		app.ID, app.Name, app.Type, app.Description, app.Status, app.MonthlyBudgetUSD, metaJSON))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("application: not found")
		}
		return fmt.Errorf("application: update failed: %w", err)
	}
	*app = *updated
	return nil
}

func (r *ApplicationRepository) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("application: empty id")
	}
	query := `DELETE FROM applications WHERE id = $1::uuid`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("application: delete failed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("application: not found")
	}
	return nil
}
