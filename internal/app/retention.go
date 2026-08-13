package app

import (
	"context"
	"time"

	"github.com/betta-labs/bettagate/internal/observability/logger"
	repoPostgres "github.com/betta-labs/bettagate/internal/repository/postgres"
)

// startRetentionJob periodically prunes usage events and admin audit events
// older than the configured retention window (BG_RETENTION_DAYS, 0 = disabled).
func startRetentionJob(ctx context.Context, usageRepo *repoPostgres.UsageRepository, auditRepo *repoPostgres.AdminEventRepository, days int, log *logger.Logger) {
	if days <= 0 || (usageRepo == nil && auditRepo == nil) {
		return
	}
	run := func() {
		if usageRepo != nil {
			if n, err := usageRepo.DeleteOlderThan(ctx, days); err == nil && n > 0 {
				log.Info("retention: pruned usage events", logger.Int("days", days), logger.Int64("rows", n))
			}
		}
		if auditRepo != nil {
			if n, err := auditRepo.DeleteOlderThan(ctx, days); err == nil && n > 0 {
				log.Info("retention: pruned admin audit events", logger.Int("days", days), logger.Int64("rows", n))
			}
		}
	}

	go func() {
		run()
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				run()
			case <-ctx.Done():
				return
			}
		}
	}()
	log.Info("retention job started", logger.Int("retention_days", days))
}
