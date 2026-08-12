package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	domainWebhook "github.com/betta-labs/bettagate/internal/domain/webhook"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WebhookRepository struct {
	pool *pgxpool.Pool
}

func NewWebhookRepository(pool *pgxpool.Pool) *WebhookRepository {
	return &WebhookRepository{pool: pool}
}

func (r *WebhookRepository) Create(ctx context.Context, ep *domainWebhook.WebhookEndpoint) error {
	if ep == nil || ep.Name == "" || ep.URL == "" {
		return errors.New("webhook: invalid endpoint struct")
	}

	eventsJSON, err := json.Marshal(ep.Events)
	if err != nil {
		eventsJSON = []byte("[]")
	}

	if ep.OrganizationID == "" {
		ep.OrganizationID = "*"
	}

	query := `
		INSERT INTO webhook_endpoints (organization_id, name, url, secret, events, status)
		VALUES ($1, $2, $3, $4, $5, 'active')
		RETURNING id, created_at, updated_at
	`

	err = r.pool.QueryRow(ctx, query,
		ep.OrganizationID, ep.Name, ep.URL, ep.Secret, eventsJSON,
	).Scan(&ep.ID, &ep.CreatedAt, &ep.UpdatedAt)

	if err != nil {
		return fmt.Errorf("webhook: failed to insert endpoint: %w", err)
	}
	return nil
}

func (r *WebhookRepository) ListAll(ctx context.Context) ([]*domainWebhook.WebhookEndpoint, error) {
	query := `
		SELECT id, organization_id, name, url, COALESCE(secret, ''), events, status, created_at, updated_at
		FROM webhook_endpoints
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("webhook: query all failed: %w", err)
	}
	defer rows.Close()

	var endpoints []*domainWebhook.WebhookEndpoint
	for rows.Next() {
		var ep domainWebhook.WebhookEndpoint
		var eventsJSON []byte

		if err := rows.Scan(
			&ep.ID, &ep.OrganizationID, &ep.Name, &ep.URL, &ep.Secret, &eventsJSON, &ep.Status, &ep.CreatedAt, &ep.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if len(eventsJSON) > 0 {
			_ = json.Unmarshal(eventsJSON, &ep.Events)
		}
		endpoints = append(endpoints, &ep)
	}
	return endpoints, nil
}

func (r *WebhookRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM webhook_endpoints WHERE id = $1::uuid`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("webhook: delete failed: %w", err)
	}
	return nil
}
