package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domainAudit "github.com/betta-labs/bettagate/internal/domain/audit"
)

type RequestAuditRepository struct {
	pool *pgxpool.Pool
}

func NewRequestAuditRepository(pool *pgxpool.Pool) *RequestAuditRepository {
	return &RequestAuditRepository{pool: pool}
}

func (r *RequestAuditRepository) Insert(ctx context.Context, log *domainAudit.RequestAuditLog) error {
	if r == nil || r.pool == nil || log == nil || log.RequestID == "" {
		return errors.New("request_audit: request_id is required")
	}

	query := `
		INSERT INTO request_audit_logs (
			request_id, organization_id, application_id, api_key_id,
			model, upstream_model, provider_id, status_code,
			prompt_tokens, completion_tokens, latency_ms,
			anonymized_prompt, anonymized_response, created_at
		) VALUES (
			$1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid,
			$5, $6, $7, $8, $9, $10, $11, $12, $13, now()
		)
	`

	_, err := r.pool.Exec(ctx, query,
		log.RequestID,
		log.OrgID,
		log.AppID,
		log.APIKeyID,
		log.Model,
		log.UpstreamModel,
		log.ProviderID,
		log.StatusCode,
		log.PromptTokens,
		log.CompletionTokens,
		log.LatencyMS,
		log.AnonymizedPrompt,
		log.AnonymizedResponse,
	)
	if err != nil {
		return fmt.Errorf("request_audit: insert failed: %w", err)
	}
	return nil
}

func (r *RequestAuditRepository) ListByOrg(ctx context.Context, orgID string, limit, offset int) ([]*domainAudit.RequestAuditLog, error) {
	if r == nil || r.pool == nil {
		return []*domainAudit.RequestAuditLog{}, nil
	}
	if limit <= 0 {
		limit = 50
	}

	query := `
		SELECT id, request_id, COALESCE(organization_id::text, ''), COALESCE(application_id::text, ''), COALESCE(api_key_id::text, ''),
		       model, COALESCE(upstream_model, ''), COALESCE(provider_id, ''), status_code,
		       prompt_tokens, completion_tokens, latency_ms,
		       COALESCE(anonymized_prompt, ''), COALESCE(anonymized_response, ''), created_at
		FROM request_audit_logs
		WHERE (organization_id = NULLIF($1, '')::uuid OR $1 = '' OR $1 = '*')
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("request_audit: list failed: %w", err)
	}
	defer rows.Close()

	var list []*domainAudit.RequestAuditLog
	for rows.Next() {
		var log domainAudit.RequestAuditLog
		if err := rows.Scan(
			&log.ID, &log.RequestID, &log.OrgID, &log.AppID, &log.APIKeyID,
			&log.Model, &log.UpstreamModel, &log.ProviderID, &log.StatusCode,
			&log.PromptTokens, &log.CompletionTokens, &log.LatencyMS,
			&log.AnonymizedPrompt, &log.AnonymizedResponse, &log.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("request_audit: scan failed: %w", err)
		}
		list = append(list, &log)
	}
	return list, nil
}

func (r *RequestAuditRepository) GetByRequestID(ctx context.Context, requestID string) (*domainAudit.RequestAuditLog, error) {
	if r == nil || r.pool == nil || requestID == "" {
		return nil, errors.New("request_audit: request_id is required")
	}

	query := `
		SELECT id, request_id, COALESCE(organization_id::text, ''), COALESCE(application_id::text, ''), COALESCE(api_key_id::text, ''),
		       model, COALESCE(upstream_model, ''), COALESCE(provider_id, ''), status_code,
		       prompt_tokens, completion_tokens, latency_ms,
		       COALESCE(anonymized_prompt, ''), COALESCE(anonymized_response, ''), created_at
		FROM request_audit_logs
		WHERE request_id = $1
		LIMIT 1
	`

	var log domainAudit.RequestAuditLog
	err := r.pool.QueryRow(ctx, query, requestID).Scan(
		&log.ID, &log.RequestID, &log.OrgID, &log.AppID, &log.APIKeyID,
		&log.Model, &log.UpstreamModel, &log.ProviderID, &log.StatusCode,
		&log.PromptTokens, &log.CompletionTokens, &log.LatencyMS,
		&log.AnonymizedPrompt, &log.AnonymizedResponse, &log.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("request_audit: query by request_id failed: %w", err)
	}
	return &log, nil
}
