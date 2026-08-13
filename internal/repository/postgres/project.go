package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainProject "github.com/betta-labs/bettagate/internal/domain/project"
)

type ProjectRepository struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

const projectColumns = `id, organization_id, name, type, description, status, metadata, created_at, updated_at`

func scanProject(row pgx.Row) (*domainProject.Project, error) {
	var p domainProject.Project
	var metaJSON []byte
	if err := row.Scan(&p.ID, &p.OrgID, &p.Name, &p.Type, &p.Description, &p.Status, &metaJSON, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	if len(metaJSON) > 0 {
		_ = json.Unmarshal(metaJSON, &p.Metadata)
	}
	return &p, nil
}

func (r *ProjectRepository) Create(ctx context.Context, p *domainProject.Project) error {
	if p == nil || p.Name == "" || p.OrgID == "" {
		return errors.New("project: name and organization_id are required")
	}
	metaJSON, _ := json.Marshal(p.Metadata)
	query := `
		INSERT INTO projects (id, organization_id, name, type, description, status, metadata, created_at, updated_at)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2::uuid, $3, $4, $5,
		        COALESCE(NULLIF($6, ''), 'active'), $7, now(), now())
		RETURNING ` + projectColumns
	created, err := scanProject(r.pool.QueryRow(ctx, query, p.ID, p.OrgID, p.Name, p.Type, p.Description, p.Status, metaJSON))
	if err != nil {
		return fmt.Errorf("project: create failed: %w", err)
	}
	*p = *created
	return nil
}

func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*domainProject.Project, error) {
	query := `SELECT ` + projectColumns + ` FROM projects WHERE id = $1::uuid`
	p, err := scanProject(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("project: get by id: %w", err)
	}
	return p, nil
}

func (r *ProjectRepository) ListByOrgID(ctx context.Context, orgID string) ([]*domainProject.Project, error) {
	query := `SELECT ` + projectColumns + ` FROM projects WHERE organization_id = $1::uuid ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("project: list failed: %w", err)
	}
	defer rows.Close()
	var projects []*domainProject.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("project: scan failed: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *ProjectRepository) Update(ctx context.Context, p *domainProject.Project) error {
	if p == nil || p.ID == "" {
		return errors.New("project: id is required")
	}
	metaJSON, _ := json.Marshal(p.Metadata)
	query := `
		UPDATE projects SET
			name = COALESCE(NULLIF($2, ''), name),
			type = COALESCE($3, type),
			description = COALESCE($4, description),
			status = COALESCE(NULLIF($5, ''), status),
			metadata = $6,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING ` + projectColumns
	updated, err := scanProject(r.pool.QueryRow(ctx, query, p.ID, p.Name, p.Type, p.Description, p.Status, metaJSON))
	if err != nil {
		return fmt.Errorf("project: update failed: %w", err)
	}
	*p = *updated
	return nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM projects WHERE id = $1::uuid`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("project: delete failed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("project: not found")
	}
	return nil
}
