package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
)

type UsageRepository struct {
	pool *pgxpool.Pool
}

func NewUsageRepository(pool *pgxpool.Pool) *UsageRepository {
	return &UsageRepository{pool: pool}
}

func (r *UsageRepository) Insert(ctx context.Context, evt *domainUsage.UsageEvent) error {
	if evt == nil || evt.RequestID == "" || evt.OrgID == "" {
		return errors.New("usage: invalid usage event struct")
	}

	metadataJSON, err := json.Marshal(evt.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO usage_events (
			id, request_id, organization_id, api_key_id, application_id, user_id, provider_id, model_id,
			input_tokens, output_tokens, total_tokens, usage_available, estimated_cost, currency, latency_ms,
			status, error_code, metadata, created_at
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3::uuid,
			CASE WHEN $4 ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN $4::uuid ELSE NULL END,
			CASE WHEN $5 ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN $5::uuid ELSE NULL END,
			CASE WHEN $6 ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN $6::uuid ELSE NULL END,
			CASE WHEN $7 ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN $7::uuid ELSE NULL END,
			$8,
			$9, $10, $11, $12, $13, $14, $15,
			$16, $17, $18, COALESCE(NULLIF($19, '0001-01-01T00:00:00Z'::timestamptz), now())
		) RETURNING id, created_at
	`

	err = r.pool.QueryRow(ctx, query,
		evt.ID,
		evt.RequestID,
		evt.OrgID,
		evt.APIKeyID,
		evt.AppID,
		evt.UserID,
		evt.ProviderID,
		evt.ModelID,
		evt.InputTokens,
		evt.OutputTokens,
		evt.TotalTokens,
		evt.UsageAvailable,
		evt.EstimatedCost,
		evt.Currency,
		evt.LatencyMs,
		evt.Status,
		evt.ErrorCode,
		metadataJSON,
		evt.CreatedAt,
	).Scan(&evt.ID, &evt.CreatedAt)

	if err != nil {
		return fmt.Errorf("usage: failed to insert usage event: %w", err)
	}
	return nil
}

func (r *UsageRepository) BatchInsert(ctx context.Context, events []*domainUsage.UsageEvent) error {
	if len(events) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	query := `
		INSERT INTO usage_events (
			id, request_id, organization_id, api_key_id, application_id, user_id, provider_id, model_id,
			input_tokens, output_tokens, total_tokens, usage_available, estimated_cost, currency, latency_ms,
			status, error_code, metadata, created_at
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3::uuid, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13, $14, $15,
			$16, $17, $18, COALESCE(NULLIF($19, '0001-01-01T00:00:00Z'::timestamptz), now())
		)
	`

	for _, evt := range events {
		metadataJSON, _ := json.Marshal(evt.Metadata)
		batch.Queue(query,
			evt.ID, evt.RequestID, evt.OrgID, evt.APIKeyID, evt.AppID, evt.UserID, evt.ProviderID, evt.ModelID,
			evt.InputTokens, evt.OutputTokens, evt.TotalTokens, evt.UsageAvailable, evt.EstimatedCost, evt.Currency, evt.LatencyMs,
			evt.Status, evt.ErrorCode, metadataJSON, evt.CreatedAt,
		)
	}

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < len(events); i++ {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("usage: batch insert failed on item %d: %w", i, err)
		}
	}

	return nil
}

func (r *UsageRepository) GetSummary(ctx context.Context, orgID string, from, to time.Time) (*domainUsage.UsageSummary, error) {
	summary := &domainUsage.UsageSummary{
		OrgID:       orgID,
		PeriodStart: from,
		PeriodEnd:   to,
	}

	if orgID == "" || orgID == "*" {
		// Cross-organization aggregate (single-org v0.1 deployments, dashboard).
		query := `
			SELECT
				COALESCE(COUNT(*), 0) AS total_requests,
				COALESCE(SUM(input_tokens), 0) AS total_prompt_tokens,
				COALESCE(SUM(output_tokens), 0) AS total_completion_tokens,
				COALESCE(SUM(total_tokens), 0) AS total_tokens,
				COALESCE(SUM(estimated_cost), 0.0) AS total_cost
			FROM usage_events
			WHERE created_at >= $1 AND created_at <= $2
		`
		if err := r.pool.QueryRow(ctx, query, from, to).Scan(
			&summary.TotalRequests,
			&summary.TotalPromptTokens,
			&summary.TotalCompletionTokens,
			&summary.TotalTokens,
			&summary.TotalCost,
		); err != nil {
			return nil, fmt.Errorf("usage: query summary failed: %w", err)
		}
		return summary, nil
	}

	query := `
		SELECT
			COALESCE(COUNT(*), 0) AS total_requests,
			COALESCE(SUM(input_tokens), 0) AS total_prompt_tokens,
			COALESCE(SUM(output_tokens), 0) AS total_completion_tokens,
			COALESCE(SUM(total_tokens), 0) AS total_tokens,
			COALESCE(SUM(estimated_cost), 0.0) AS total_cost
		FROM usage_events
		WHERE organization_id = $1::uuid AND created_at >= $2 AND created_at <= $3
	`

	err := r.pool.QueryRow(ctx, query, orgID, from, to).Scan(
		&summary.TotalRequests,
		&summary.TotalPromptTokens,
		&summary.TotalCompletionTokens,
		&summary.TotalTokens,
		&summary.TotalCost,
	)

	if err != nil {
		return nil, fmt.Errorf("usage: query summary failed: %w", err)
	}

	return summary, nil
}

func (r *UsageRepository) GetAppSummary(ctx context.Context, appID string, from, to time.Time) (*domainUsage.UsageSummary, error) {
	query := `
		SELECT
			COALESCE(COUNT(*), 0) AS total_requests,
			COALESCE(SUM(input_tokens), 0) AS total_prompt_tokens,
			COALESCE(SUM(output_tokens), 0) AS total_completion_tokens,
			COALESCE(SUM(total_tokens), 0) AS total_tokens,
			COALESCE(SUM(estimated_cost), 0.0) AS total_cost
		FROM usage_events
		WHERE application_id = $1::uuid AND created_at >= $2 AND created_at <= $3
	`

	summary := &domainUsage.UsageSummary{
		AppID:       &appID,
		PeriodStart: from,
		PeriodEnd:   to,
	}

	err := r.pool.QueryRow(ctx, query, appID, from, to).Scan(
		&summary.TotalRequests,
		&summary.TotalPromptTokens,
		&summary.TotalCompletionTokens,
		&summary.TotalTokens,
		&summary.TotalCost,
	)

	if err != nil {
		return nil, fmt.Errorf("usage: query app summary failed: %w", err)
	}

	return summary, nil
}

func (r *UsageRepository) GetKeySummary(ctx context.Context, keyID string, from, to time.Time) (*domainUsage.UsageSummary, error) {
	query := `
		SELECT
			COALESCE(COUNT(*), 0) AS total_requests,
			COALESCE(SUM(input_tokens), 0) AS total_prompt_tokens,
			COALESCE(SUM(output_tokens), 0) AS total_completion_tokens,
			COALESCE(SUM(total_tokens), 0) AS total_tokens,
			COALESCE(SUM(estimated_cost), 0.0) AS total_cost
		FROM usage_events
		WHERE api_key_id = $1::uuid AND created_at >= $2 AND created_at <= $3
	`

	summary := &domainUsage.UsageSummary{
		PeriodStart: from,
		PeriodEnd:   to,
	}
	if err := r.pool.QueryRow(ctx, query, keyID, from, to).Scan(
		&summary.TotalRequests,
		&summary.TotalPromptTokens,
		&summary.TotalCompletionTokens,
		&summary.TotalTokens,
		&summary.TotalCost,
	); err != nil {
		return nil, fmt.Errorf("usage: query key summary failed: %w", err)
	}
	return summary, nil
}

// GetAppBreakdown returns per-application usage/cost rollups for an
// organization within a time window, ordered by cost descending.
func (r *UsageRepository) GetAppBreakdown(ctx context.Context, orgID string, from, to time.Time) ([]*domainUsage.UsageSummary, error) {
	query := `
		SELECT COALESCE(a.name, 'unknown'), u.application_id,
		       COUNT(*),
		       COALESCE(SUM(u.input_tokens), 0),
		       COALESCE(SUM(u.output_tokens), 0),
		       COALESCE(SUM(u.total_tokens), 0),
		       COALESCE(SUM(u.estimated_cost), 0.0)
		FROM usage_events u
		LEFT JOIN applications a ON a.id = u.application_id
		WHERE u.organization_id = $1::uuid AND u.created_at >= $2 AND u.created_at <= $3
		GROUP BY u.application_id, a.name
		ORDER BY 7 DESC
	`
	rows, err := r.pool.Query(ctx, query, orgID, from, to)
	if err != nil {
		return nil, fmt.Errorf("usage: app breakdown failed: %w", err)
	}
	defer rows.Close()

	var summaries []*domainUsage.UsageSummary
	for rows.Next() {
		s := &domainUsage.UsageSummary{OrgID: orgID, PeriodStart: from, PeriodEnd: to}
		if err := rows.Scan(
			&s.AppName, &s.AppID,
			&s.TotalRequests, &s.TotalPromptTokens, &s.TotalCompletionTokens, &s.TotalTokens, &s.TotalCost,
		); err != nil {
			return nil, fmt.Errorf("usage: scan app breakdown failed: %w", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, nil
}

// GetTimeseries returns per-day usage rollups for an organization.
func (r *UsageRepository) GetTimeseries(ctx context.Context, orgID string, from, to time.Time) ([]*domainUsage.TimeseriesPoint, error) {
	whereOrg := `u.organization_id = $1::uuid AND `
	args := []any{orgID, from, to}
	if orgID == "" || orgID == "*" {
		whereOrg = ""
		args = []any{from, to}
	}
	query := `
		SELECT date_trunc('day', created_at) AS day,
		       COUNT(*),
		       COUNT(*) FILTER (WHERE status <> 'success'),
		       COALESCE(SUM(input_tokens), 0),
		       COALESCE(SUM(output_tokens), 0),
		       COALESCE(SUM(total_tokens), 0),
		       COALESCE(SUM(estimated_cost), 0.0)
		FROM usage_events u
		WHERE ` + whereOrg + `created_at >= $` + fmt.Sprintf("%d", len(args)-1) + ` AND created_at <= $` + fmt.Sprintf("%d", len(args)) + `
		GROUP BY 1
		ORDER BY 1
	`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("usage: timeseries failed: %w", err)
	}
	defer rows.Close()

	var points []*domainUsage.TimeseriesPoint
	for rows.Next() {
		var p domainUsage.TimeseriesPoint
		if err := rows.Scan(&p.Day, &p.Requests, &p.Errors, &p.PromptTokens, &p.CompletionTokens, &p.TotalTokens, &p.Cost); err != nil {
			return nil, fmt.Errorf("usage: scan timeseries: %w", err)
		}
		points = append(points, &p)
	}
	return points, nil
}

// GetProjectBreakdown returns per-project usage/cost rollups (project bound
// via the API key), ordered by cost descending.
func (r *UsageRepository) GetProjectBreakdown(ctx context.Context, orgID string, from, to time.Time) ([]*domainUsage.UsageSummary, error) {
	query := `
		SELECT COALESCE(p.name, 'unassigned'),
		       COUNT(*),
		       COALESCE(SUM(u.input_tokens), 0),
		       COALESCE(SUM(u.output_tokens), 0),
		       COALESCE(SUM(u.total_tokens), 0),
		       COALESCE(SUM(u.estimated_cost), 0.0)
		FROM usage_events u
		LEFT JOIN api_keys k ON k.id = u.api_key_id
		LEFT JOIN projects p ON p.id = k.project_id
		WHERE u.organization_id = $1::uuid AND u.created_at >= $2 AND u.created_at <= $3
		GROUP BY p.name
		ORDER BY 6 DESC
	`
	rows, err := r.pool.Query(ctx, query, orgID, from, to)
	if err != nil {
		return nil, fmt.Errorf("usage: project breakdown failed: %w", err)
	}
	defer rows.Close()

	var summaries []*domainUsage.UsageSummary
	for rows.Next() {
		s := &domainUsage.UsageSummary{OrgID: orgID, PeriodStart: from, PeriodEnd: to}
		if err := rows.Scan(&s.ProjectName, &s.TotalRequests, &s.TotalPromptTokens, &s.TotalCompletionTokens, &s.TotalTokens, &s.TotalCost); err != nil {
			return nil, fmt.Errorf("usage: scan project breakdown: %w", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, nil
}

// GetUserBreakdown aggregates token usage and cost per employee / user.
func (r *UsageRepository) GetUserBreakdown(ctx context.Context, orgID string, from, to time.Time) ([]*domainUsage.UserUsageSummary, error) {
	query := `
		SELECT COALESCE(u.user_id::text, NULLIF(u.metadata->>'user', ''), 'system_anonymous'),
		       COALESCE(usr.email, NULLIF(u.metadata->>'user', ''), 'service_account'),
		       COUNT(*),
		       COALESCE(SUM(u.input_tokens), 0),
		       COALESCE(SUM(u.output_tokens), 0),
		       COALESCE(SUM(u.total_tokens), 0),
		       COALESCE(SUM(u.estimated_cost), 0.0)
		FROM usage_events u
		LEFT JOIN users usr ON usr.id = u.user_id
		WHERE u.organization_id = $1::uuid AND u.created_at >= $2 AND u.created_at <= $3
		GROUP BY COALESCE(u.user_id::text, NULLIF(u.metadata->>'user', ''), 'system_anonymous'),
		         COALESCE(usr.email, NULLIF(u.metadata->>'user', ''), 'service_account')
		ORDER BY 7 DESC
	`
	rows, err := r.pool.Query(ctx, query, orgID, from, to)
	if err != nil {
		return nil, fmt.Errorf("usage: user breakdown failed: %w", err)
	}
	defer rows.Close()

	var summaries []*domainUsage.UserUsageSummary
	for rows.Next() {
		var s domainUsage.UserUsageSummary
		if err := rows.Scan(&s.UserID, &s.UserEmail, &s.TotalRequests, &s.TotalPromptTokens, &s.TotalCompletionTokens, &s.TotalTokens, &s.TotalCost); err != nil {
			return nil, fmt.Errorf("usage: scan user breakdown: %w", err)
		}
		summaries = append(summaries, &s)
	}
	return summaries, nil
}

// GetInterceptionSummary aggregates blocked requests categorized by security / governance reason.
func (r *UsageRepository) GetInterceptionSummary(ctx context.Context, orgID string, from, to time.Time) (*domainUsage.InterceptionSummary, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE status = 'blocked' OR error_code IS NOT NULL) AS total_blocked,
			COUNT(*) FILTER (WHERE error_code = 'pii_violation' OR error_code = 'pii_blocked') AS pii_blocked,
			COUNT(*) FILTER (WHERE error_code = 'guardrail_blocked' OR error_code = 'prompt_injection') AS guardrail_blocked,
			COUNT(*) FILTER (WHERE error_code = 'budget_exceeded') AS quota_blocked,
			COUNT(*) FILTER (WHERE error_code = 'rate_limit_exceeded' OR error_code = 'concurrency_exceeded') AS rate_limit_blocked
		FROM usage_events
		WHERE organization_id = $1::uuid AND created_at >= $2 AND created_at <= $3
	`
	var sum domainUsage.InterceptionSummary
	err := r.pool.QueryRow(ctx, query, orgID, from, to).Scan(
		&sum.TotalBlocked,
		&sum.PIIBlocked,
		&sum.GuardrailBlocked,
		&sum.QuotaBlocked,
		&sum.RateLimitBlocked,
	)
	if err != nil {
		return &domainUsage.InterceptionSummary{}, nil
	}
	return &sum, nil
}

// DeleteOlderThan removes usage events older than the given number of days
// (GDPR / retention policy).
func (r *UsageRepository) DeleteOlderThan(ctx context.Context, days int) (int64, error) {
	query := `DELETE FROM usage_events WHERE created_at < now() - make_interval(days => $1)`
	tag, err := r.pool.Exec(ctx, query, days)
	if err != nil {
		return 0, fmt.Errorf("usage: retention delete failed: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (r *UsageRepository) ListEvents(ctx context.Context, orgID string, from, to time.Time, limit int) ([]*domainUsage.UsageEvent, error) {
	if limit <= 0 {
		limit = 1000
	}

	whereClause := "created_at >= $1 AND created_at <= $2"
	args := []any{from, to}

	if orgID != "" && orgID != "*" {
		whereClause += " AND organization_id = $3::uuid"
		args = append(args, orgID)
	}

	query := fmt.Sprintf(`
		SELECT id, request_id, organization_id, api_key_id, application_id, user_id, provider_id, model_id,
		       input_tokens, output_tokens, total_tokens, usage_available, estimated_cost, currency, latency_ms,
		       status, error_code, metadata, created_at
		FROM usage_events
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, whereClause, len(args)+1)

	args = append(args, limit)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("usage: list events failed: %w", err)
	}
	defer rows.Close()

	var events []*domainUsage.UsageEvent
	for rows.Next() {
		var evt domainUsage.UsageEvent
		var metadataJSON []byte

		if err := rows.Scan(
			&evt.ID, &evt.RequestID, &evt.OrgID, &evt.APIKeyID, &evt.AppID, &evt.UserID, &evt.ProviderID, &evt.ModelID,
			&evt.InputTokens, &evt.OutputTokens, &evt.TotalTokens, &evt.UsageAvailable, &evt.EstimatedCost, &evt.Currency, &evt.LatencyMs,
			&evt.Status, &evt.ErrorCode, &metadataJSON, &evt.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &evt.Metadata)
		}
		events = append(events, &evt)
	}

	return events, nil
}
