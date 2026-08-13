package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainPrompt "github.com/betta-labs/bettagate/internal/domain/prompt"
)

type PromptRepository struct {
	pool *pgxpool.Pool
}

func NewPromptRepository(pool *pgxpool.Pool) *PromptRepository {
	return &PromptRepository{pool: pool}
}

const promptSelect = `
	SELECT p.id, p.organization_id, p.name, p.description, p.status, p.created_at, p.updated_at,
	       (SELECT MAX(v.version) FROM prompt_versions v WHERE v.prompt_id = p.id) AS current_version,
	       (SELECT v.template FROM prompt_versions v WHERE v.prompt_id = p.id ORDER BY v.version DESC LIMIT 1) AS template,
	       (SELECT v.variables FROM prompt_versions v WHERE v.prompt_id = p.id ORDER BY v.version DESC LIMIT 1) AS variables
	FROM prompts p
`

func scanPrompt(row pgx.Row) (*domainPrompt.Prompt, error) {
	var p domainPrompt.Prompt
	var variablesJSON []byte
	if err := row.Scan(
		&p.ID, &p.OrgID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt,
		&p.CurrentVersion, &p.Template, &variablesJSON,
	); err != nil {
		return nil, err
	}
	if len(variablesJSON) > 0 {
		_ = json.Unmarshal(variablesJSON, &p.Variables)
	}
	return &p, nil
}

func (r *PromptRepository) Create(ctx context.Context, p *domainPrompt.Prompt, template string, variables []string) error {
	if p == nil || p.Name == "" || p.OrgID == "" {
		return errors.New("prompt: name and organization_id are required")
	}
	if template == "" {
		return errors.New("prompt: template is required")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("prompt: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	insertPrompt := `
		INSERT INTO prompts (organization_id, name, description, status, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, COALESCE(NULLIF($4, ''), 'active'), now(), now())
		RETURNING id, created_at, updated_at
	`
	if err := tx.QueryRow(ctx, insertPrompt, p.OrgID, p.Name, p.Description, p.Status).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return fmt.Errorf("prompt: insert prompt: %w", err)
	}
	version, err := insertVersion(ctx, tx, p.ID, 1, template, variables, "")
	if err != nil {
		return err
	}
	v := 1
	p.CurrentVersion = &v
	p.Template = template
	p.Variables = variables
	_ = version
	return tx.Commit(ctx)
}

func (r *PromptRepository) ListByOrg(ctx context.Context, orgID string) ([]*domainPrompt.Prompt, error) {
	query := promptSelect + ` WHERE p.organization_id = $1::uuid ORDER BY p.created_at DESC`
	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("prompt: list failed: %w", err)
	}
	defer rows.Close()

	var prompts []*domainPrompt.Prompt
	for rows.Next() {
		p, err := scanPrompt(rows)
		if err != nil {
			return nil, fmt.Errorf("prompt: scan failed: %w", err)
		}
		prompts = append(prompts, p)
	}
	return prompts, nil
}

func (r *PromptRepository) GetByID(ctx context.Context, id string) (*domainPrompt.Prompt, error) {
	query := promptSelect + ` WHERE p.id = $1::uuid`
	p, err := scanPrompt(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("prompt: get by id: %w", err)
	}
	return p, nil
}

func (r *PromptRepository) GetVersion(ctx context.Context, promptID string, version int) (*domainPrompt.PromptVersion, error) {
	query := `
		SELECT id, prompt_id, version, template, variables, created_by, created_at
		FROM prompt_versions
		WHERE prompt_id = $1::uuid AND version = $2
	`
	var v domainPrompt.PromptVersion
	var variablesJSON []byte
	if err := r.pool.QueryRow(ctx, query, promptID, version).Scan(
		&v.ID, &v.PromptID, &v.Version, &v.Template, &variablesJSON, &v.CreatedBy, &v.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("prompt: get version: %w", err)
	}
	_ = json.Unmarshal(variablesJSON, &v.Variables)
	return &v, nil
}

func (r *PromptRepository) ListVersions(ctx context.Context, promptID string) ([]*domainPrompt.PromptVersion, error) {
	query := `
		SELECT id, prompt_id, version, template, variables, created_by, created_at
		FROM prompt_versions
		WHERE prompt_id = $1::uuid
		ORDER BY version DESC
	`
	rows, err := r.pool.Query(ctx, query, promptID)
	if err != nil {
		return nil, fmt.Errorf("prompt: list versions: %w", err)
	}
	defer rows.Close()

	var versions []*domainPrompt.PromptVersion
	for rows.Next() {
		var v domainPrompt.PromptVersion
		var varsJSON []byte
		if err := rows.Scan(&v.ID, &v.PromptID, &v.Version, &v.Template, &varsJSON, &v.CreatedBy, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("prompt: scan version: %w", err)
		}
		_ = json.Unmarshal(varsJSON, &v.Variables)
		versions = append(versions, &v)
	}
	return versions, nil
}

func (r *PromptRepository) AddVersion(ctx context.Context, promptID, template string, variables []string, createdBy string) (*domainPrompt.PromptVersion, error) {
	if template == "" {
		return nil, errors.New("prompt: template is required")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("prompt: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var next int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) + 1 FROM prompt_versions WHERE prompt_id = $1::uuid`, promptID).Scan(&next); err != nil {
		return nil, fmt.Errorf("prompt: next version: %w", err)
	}
	version, err := insertVersion(ctx, tx, promptID, next, template, variables, createdBy)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE prompts SET updated_at = now() WHERE id = $1::uuid`, promptID); err != nil {
		return nil, fmt.Errorf("prompt: touch prompt: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return version, nil
}

func (r *PromptRepository) Update(ctx context.Context, p *domainPrompt.Prompt) error {
	if p == nil || p.ID == "" {
		return errors.New("prompt: id is required")
	}
	query := `
		UPDATE prompts SET
			name = COALESCE(NULLIF($2, ''), name),
			description = COALESCE($3, description),
			status = COALESCE(NULLIF($4, ''), status),
			updated_at = now()
		WHERE id = $1::uuid
	`
	if _, err := r.pool.Exec(ctx, query, p.ID, p.Name, p.Description, p.Status); err != nil {
		return fmt.Errorf("prompt: update failed: %w", err)
	}
	return nil
}

func (r *PromptRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM prompts WHERE id = $1::uuid`
	if _, err := r.pool.Exec(ctx, query, id); err != nil {
		return fmt.Errorf("prompt: delete failed: %w", err)
	}
	return nil
}

type versionTx interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func insertVersion(ctx context.Context, tx versionTx, promptID string, version int, template string, variables []string, createdBy string) (*domainPrompt.PromptVersion, error) {
	variablesJSON, _ := json.Marshal(variables)
	query := `
		INSERT INTO prompt_versions (prompt_id, version, template, variables, created_by, created_at)
		VALUES ($1::uuid, $2, $3, $4, NULLIF($5, ''), now())
		RETURNING id, prompt_id, version, template, variables, created_by, created_at
	`
	var v domainPrompt.PromptVersion
	var varsJSON []byte
	if err := tx.QueryRow(ctx, query, promptID, version, template, variablesJSON, createdBy).Scan(
		&v.ID, &v.PromptID, &v.Version, &v.Template, &varsJSON, &v.CreatedBy, &v.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("prompt: insert version: %w", err)
	}
	_ = json.Unmarshal(varsJSON, &v.Variables)
	return &v, nil
}
