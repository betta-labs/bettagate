package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainOrg "github.com/betta-labs/bettagate/internal/domain/organization"
)

type OrganizationRepository struct {
	pool *pgxpool.Pool
}

func NewOrganizationRepository(pool *pgxpool.Pool) *OrganizationRepository {
	return &OrganizationRepository{pool: pool}
}

const orgColumns = `id, name, slug, status, metadata, created_at, updated_at`

func scanOrganization(row pgx.Row) (*domainOrg.Organization, error) {
	var org domainOrg.Organization
	var metaJSON []byte
	if err := row.Scan(
		&org.ID, &org.Name, &org.Slug, &org.Status, &metaJSON, &org.CreatedAt, &org.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if len(metaJSON) > 0 {
		_ = json.Unmarshal(metaJSON, &org.Metadata)
	}
	return &org, nil
}

func (r *OrganizationRepository) Create(ctx context.Context, org *domainOrg.Organization) error {
	if org == nil || org.Name == "" || org.Slug == "" {
		return errors.New("organization: name and slug are required")
	}
	metaJSON, err := json.Marshal(org.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}
	query := `
		INSERT INTO organizations (id, name, slug, status, metadata, created_at, updated_at)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3,
		        COALESCE(NULLIF($4, ''), 'active'), $5, now(), now())
		RETURNING ` + orgColumns
	created, err := scanOrganization(r.pool.QueryRow(ctx, query,
		org.ID, org.Name, org.Slug, org.Status, metaJSON))
	if err != nil {
		return fmt.Errorf("organization: create failed: %w", err)
	}
	*org = *created
	return nil
}

func (r *OrganizationRepository) GetByID(ctx context.Context, id string) (*domainOrg.Organization, error) {
	if id == "" {
		return nil, errors.New("organization: empty id")
	}
	query := `SELECT ` + orgColumns + ` FROM organizations WHERE id = $1::uuid`
	org, err := scanOrganization(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("organization: get by id failed: %w", err)
	}
	return org, nil
}

func (r *OrganizationRepository) List(ctx context.Context) ([]*domainOrg.Organization, error) {
	query := `SELECT ` + orgColumns + ` FROM organizations ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("organization: list failed: %w", err)
	}
	defer rows.Close()

	var orgs []*domainOrg.Organization
	for rows.Next() {
		org, err := scanOrganization(rows)
		if err != nil {
			return nil, fmt.Errorf("organization: scan failed: %w", err)
		}
		orgs = append(orgs, org)
	}
	return orgs, nil
}

func (r *OrganizationRepository) Update(ctx context.Context, org *domainOrg.Organization) error {
	if org == nil || org.ID == "" {
		return errors.New("organization: id is required")
	}
	metaJSON, err := json.Marshal(org.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}
	query := `
		UPDATE organizations SET
			name = COALESCE(NULLIF($2, ''), name),
			slug = COALESCE(NULLIF($3, ''), slug),
			status = COALESCE(NULLIF($4, ''), status),
			metadata = $5,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING ` + orgColumns
	updated, err := scanOrganization(r.pool.QueryRow(ctx, query,
		org.ID, org.Name, org.Slug, org.Status, metaJSON))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("organization: not found")
		}
		return fmt.Errorf("organization: update failed: %w", err)
	}
	*org = *updated
	return nil
}

func (r *OrganizationRepository) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("organization: empty id")
	}
	query := `DELETE FROM organizations WHERE id = $1::uuid`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("organization: delete failed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("organization: not found")
	}
	return nil
}
