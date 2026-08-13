package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	domainAudit "github.com/betta-labs/bettagate/internal/domain/audit"
)

type AdminEventRepository struct {
	pool *pgxpool.Pool
}

func NewAdminEventRepository(pool *pgxpool.Pool) *AdminEventRepository {
	return &AdminEventRepository{pool: pool}
}

func (r *AdminEventRepository) Insert(ctx context.Context, evt *domainAudit.AdminEvent) error {
	if evt == nil || evt.Action == "" || evt.ResourceType == "" {
		return fmt.Errorf("audit: invalid event struct")
	}
	detailJSON, err := json.Marshal(evt.Detail)
	if err != nil {
		detailJSON = []byte("{}")
	}
	query := `
		INSERT INTO admin_events (actor_user_id, actor_role, action, resource_type, resource_id, detail, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, COALESCE(NULLIF($7, '0001-01-01T00:00:00Z'::timestamptz), now()))
	`
	_, err = r.pool.Exec(ctx, query,
		evt.ActorUserID, evt.ActorRole, evt.Action, evt.ResourceType, evt.ResourceID, detailJSON, evt.CreatedAt)
	if err != nil {
		return fmt.Errorf("audit: insert failed: %w", err)
	}
	return nil
}

func (r *AdminEventRepository) List(ctx context.Context, limit int) ([]*domainAudit.AdminEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := `
		SELECT id, COALESCE(actor_user_id, ''), COALESCE(actor_role, ''), action, resource_type,
		       COALESCE(resource_id, ''), detail, created_at
		FROM admin_events
		ORDER BY created_at DESC
		LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("audit: list failed: %w", err)
	}
	defer rows.Close()

	var events []*domainAudit.AdminEvent
	for rows.Next() {
		var evt domainAudit.AdminEvent
		var detailJSON []byte
		if err := rows.Scan(
			&evt.ID, &evt.ActorUserID, &evt.ActorRole, &evt.Action, &evt.ResourceType,
			&evt.ResourceID, &detailJSON, &evt.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("audit: scan failed: %w", err)
		}
		if len(detailJSON) > 0 {
			_ = json.Unmarshal(detailJSON, &evt.Detail)
		}
		events = append(events, &evt)
	}
	return events, nil
}

// DeleteOlderThan removes admin audit events older than the retention window.
func (r *AdminEventRepository) DeleteOlderThan(ctx context.Context, days int) (int64, error) {
	query := `DELETE FROM admin_events WHERE created_at < now() - make_interval(days => $1)`
	tag, err := r.pool.Exec(ctx, query, days)
	if err != nil {
		return 0, fmt.Errorf("audit: retention delete failed: %w", err)
	}
	return tag.RowsAffected(), nil
}
