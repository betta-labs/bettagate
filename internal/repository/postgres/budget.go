package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainBudget "github.com/betta-labs/bettagate/internal/domain/budget"
)

type BudgetRepository struct {
	pool *pgxpool.Pool
}

func NewBudgetRepository(pool *pgxpool.Pool) *BudgetRepository {
	return &BudgetRepository{pool: pool}
}

func (r *BudgetRepository) GetByOrgID(ctx context.Context, orgID string) (*domainBudget.Budget, error) {
	if orgID == "" || orgID == "*" {
		return nil, nil
	}

	query := `
		SELECT id, organization_id, monthly_limit_usd, soft_ratio, status, created_at, updated_at
		FROM budgets
		WHERE organization_id = $1::uuid AND status = 'active'
	`
	var b domainBudget.Budget
	err := r.pool.QueryRow(ctx, query, orgID).Scan(
		&b.ID, &b.OrgID, &b.MonthlyLimit, &b.SoftRatio, &b.Status, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("budget: get by org failed: %w", err)
	}
	return &b, nil
}

func (r *BudgetRepository) Upsert(ctx context.Context, b *domainBudget.Budget) (*domainBudget.Budget, error) {
	if b == nil || b.OrgID == "" || b.OrgID == "*" {
		return nil, errors.New("budget: organization_id is required")
	}
	if b.MonthlyLimit <= 0 {
		return nil, errors.New("budget: monthly_limit_usd must be > 0")
	}
	if b.SoftRatio <= 0 || b.SoftRatio > 1 {
		b.SoftRatio = 0.80
	}
	if b.Status == "" {
		b.Status = "active"
	}

	query := `
		INSERT INTO budgets (organization_id, monthly_limit_usd, soft_ratio, status, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, now(), now())
		ON CONFLICT (organization_id) DO UPDATE SET
			monthly_limit_usd = EXCLUDED.monthly_limit_usd,
			soft_ratio = EXCLUDED.soft_ratio,
			status = EXCLUDED.status,
			updated_at = now()
		RETURNING id, organization_id, monthly_limit_usd, soft_ratio, status, created_at, updated_at
	`

	var out domainBudget.Budget
	err := r.pool.QueryRow(ctx, query, b.OrgID, b.MonthlyLimit, b.SoftRatio, b.Status).Scan(
		&out.ID, &out.OrgID, &out.MonthlyLimit, &out.SoftRatio, &out.Status, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("budget: upsert failed: %w", err)
	}
	return &out, nil
}

func (r *BudgetRepository) Delete(ctx context.Context, orgID string) error {
	if orgID == "" || orgID == "*" {
		return errors.New("budget: organization_id is required")
	}
	query := `DELETE FROM budgets WHERE organization_id = $1::uuid`
	if _, err := r.pool.Exec(ctx, query, orgID); err != nil {
		return fmt.Errorf("budget: delete failed: %w", err)
	}
	return nil
}
