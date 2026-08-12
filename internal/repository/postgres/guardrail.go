package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	domainGuard "github.com/betta-labs/bettagate/internal/domain/guardrail"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GuardrailRepository struct {
	pool *pgxpool.Pool
}

func NewGuardrailRepository(pool *pgxpool.Pool) *GuardrailRepository {
	return &GuardrailRepository{pool: pool}
}

func (r *GuardrailRepository) Create(ctx context.Context, rule *domainGuard.GuardrailRule) error {
	if rule == nil || rule.Name == "" {
		return errors.New("guardrail: invalid rule struct")
	}

	patternsJSON, err := json.Marshal(rule.Patterns)
	if err != nil {
		patternsJSON = []byte("[]")
	}

	if rule.OrganizationID == "" {
		rule.OrganizationID = "*"
	}

	query := `
		INSERT INTO guardrail_rules (organization_id, name, category, action, patterns, status)
		VALUES ($1, $2, $3, $4, $5, 'active')
		RETURNING id, created_at, updated_at
	`

	err = r.pool.QueryRow(ctx, query,
		rule.OrganizationID, rule.Name, rule.Category, rule.Action, patternsJSON,
	).Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		return fmt.Errorf("guardrail: failed to insert rule: %w", err)
	}
	return nil
}

func (r *GuardrailRepository) ListAll(ctx context.Context) ([]*domainGuard.GuardrailRule, error) {
	query := `
		SELECT id, organization_id, name, category, action, patterns, status, created_at, updated_at
		FROM guardrail_rules
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("guardrail: query all failed: %w", err)
	}
	defer rows.Close()

	var rules []*domainGuard.GuardrailRule
	for rows.Next() {
		var rule domainGuard.GuardrailRule
		var patternsJSON []byte

		if err := rows.Scan(
			&rule.ID, &rule.OrganizationID, &rule.Name, &rule.Category, &rule.Action, &patternsJSON, &rule.Status, &rule.CreatedAt, &rule.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if len(patternsJSON) > 0 {
			_ = json.Unmarshal(patternsJSON, &rule.Patterns)
		}
		rules = append(rules, &rule)
	}
	return rules, nil
}

func (r *GuardrailRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM guardrail_rules WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("guardrail: delete failed: %w", err)
	}
	return nil
}
