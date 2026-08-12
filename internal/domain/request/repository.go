package request

import "context"

type Repository interface {
	Create(ctx context.Context, log *RequestLog) error
	GetByID(ctx context.Context, id string) (*RequestLog, error)
	ListByOrgID(ctx context.Context, orgID string, limit, offset int) ([]*RequestLog, error)
}
