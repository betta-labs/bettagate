package usage

import (
	"context"
	"time"
)

type Repository interface {
	GetSummary(ctx context.Context, orgID string, from, to time.Time) (*UsageSummary, error)
	GetAppSummary(ctx context.Context, appID string, from, to time.Time) (*UsageSummary, error)
	ListEvents(ctx context.Context, orgID string, from, to time.Time, limit int) ([]*UsageEvent, error)
}
