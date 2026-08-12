package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	"github.com/betta-labs/bettagate/internal/routing"
)

type RoutingRepository struct {
	pool *pgxpool.Pool
}

func NewRoutingRepository(pool *pgxpool.Pool) *RoutingRepository {
	return &RoutingRepository{pool: pool}
}

func (r *RoutingRepository) Create(ctx context.Context, rule *domainRouting.Rule) error {
	if rule == nil || rule.OrgID == "" || rule.MatchModel == "" {
		return errors.New("routing: invalid rule struct")
	}

	targetsJSON, err := json.Marshal(rule.Targets)
	if err != nil {
		targetsJSON = []byte("[]")
	}

	metadataJSON, err := json.Marshal(rule.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO routing_rules (
			id, organization_id, name, match_model, strategy, targets, status, metadata, created_at, updated_at
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6, $7, $8, now(), now()
		) RETURNING id, created_at, updated_at
	`

	err = r.pool.QueryRow(ctx, query,
		rule.ID,
		rule.OrgID,
		rule.Name,
		rule.MatchModel,
		rule.Strategy,
		targetsJSON,
		rule.Status,
		metadataJSON,
	).Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		return fmt.Errorf("routing: failed to insert routing rule: %w", err)
	}
	return nil
}

func (r *RoutingRepository) GetByID(ctx context.Context, id string) (*domainRouting.Rule, error) {
	query := `
		SELECT id, organization_id, name, match_model, strategy, targets, status, metadata, created_at, updated_at
		FROM routing_rules
		WHERE id = $1::uuid
	`

	var rule domainRouting.Rule
	var targetsJSON []byte
	var metadataJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&rule.ID,
		&rule.OrgID,
		&rule.Name,
		&rule.MatchModel,
		&rule.Strategy,
		&targetsJSON,
		&rule.Status,
		&metadataJSON,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("routing: rule not found")
		}
		return nil, fmt.Errorf("routing: query by id failed: %w", err)
	}

	if len(targetsJSON) > 0 {
		_ = json.Unmarshal(targetsJSON, &rule.Targets)
	}
	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &rule.Metadata)
	}

	return &rule, nil
}

func (r *RoutingRepository) GetByModelAlias(ctx context.Context, orgID, alias string) (*domainRouting.Rule, error) {
	query := `
		SELECT id, organization_id, name, match_model, strategy, targets, status, metadata, created_at, updated_at
		FROM routing_rules
		WHERE organization_id = $1::uuid AND match_model = $2 AND status = 'active'
		LIMIT 1
	`

	var rule domainRouting.Rule
	var targetsJSON []byte
	var metadataJSON []byte

	err := r.pool.QueryRow(ctx, query, orgID, alias).Scan(
		&rule.ID,
		&rule.OrgID,
		&rule.Name,
		&rule.MatchModel,
		&rule.Strategy,
		&targetsJSON,
		&rule.Status,
		&metadataJSON,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("routing: active rule not found for model alias")
		}
		return nil, fmt.Errorf("routing: query by alias failed: %w", err)
	}

	if len(targetsJSON) > 0 {
		_ = json.Unmarshal(targetsJSON, &rule.Targets)
	}
	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &rule.Metadata)
	}

	return &rule, nil
}

func (r *RoutingRepository) LoadResolvedRulesForOrg(ctx context.Context, orgID string) (map[string]*routing.ResolvedRoute, error) {
	var query string
	var args []any

	if orgID == "" || orgID == "*" {
		query = `
			SELECT match_model, strategy, targets
			FROM routing_rules
			WHERE status = 'active'
		`
	} else {
		query = `
			SELECT match_model, strategy, targets
			FROM routing_rules
			WHERE organization_id = $1::uuid AND status = 'active'
		`
		args = append(args, orgID)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("routing: load active rules failed: %w", err)
	}
	defer rows.Close()

	resolvedMap := make(map[string]*routing.ResolvedRoute)
	for rows.Next() {
		var matchModel string
		var strat domainRouting.Strategy
		var targetsJSON []byte

		if err := rows.Scan(&matchModel, &strat, &targetsJSON); err != nil {
			return nil, err
		}

		var targets []routing.RouteTarget
		if len(targetsJSON) > 0 {
			_ = json.Unmarshal(targetsJSON, &targets)
		}

		resolvedMap[matchModel] = &routing.ResolvedRoute{
			MatchModel: matchModel,
			Strategy:   strat,
			Targets:    targets,
		}
	}

	return resolvedMap, nil
}

func (r *RoutingRepository) ListAll(ctx context.Context) ([]*domainRouting.Rule, error) {
	query := `
		SELECT id, organization_id, name, match_model, strategy, targets, status, metadata, created_at, updated_at
		FROM routing_rules
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("routing: list all failed: %w", err)
	}
	defer rows.Close()

	var rules []*domainRouting.Rule
	for rows.Next() {
		var rule domainRouting.Rule
		var targetsJSON []byte
		var metadataJSON []byte

		if err := rows.Scan(
			&rule.ID,
			&rule.OrgID,
			&rule.Name,
			&rule.MatchModel,
			&rule.Strategy,
			&targetsJSON,
			&rule.Status,
			&metadataJSON,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(targetsJSON) > 0 {
			_ = json.Unmarshal(targetsJSON, &rule.Targets)
		}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &rule.Metadata)
		}
		rules = append(rules, &rule)
	}

	return rules, nil
}

func (r *RoutingRepository) Update(ctx context.Context, rule *domainRouting.Rule) error {
	targetsJSON, _ := json.Marshal(rule.Targets)
	metadataJSON, _ := json.Marshal(rule.Metadata)

	query := `
		UPDATE routing_rules
		SET name = $2, match_model = $3, strategy = $4, targets = $5, status = $6, metadata = $7, updated_at = now()
		WHERE id = $1::uuid
	`
	_, err := r.pool.Exec(ctx, query, rule.ID, rule.Name, rule.MatchModel, rule.Strategy, targetsJSON, rule.Status, metadataJSON)
	return err
}

func (r *RoutingRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM routing_rules WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
