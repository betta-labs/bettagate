package guardrail

import (
	"context"
	"fmt"
	"time"

	domainGuard "github.com/betta-labs/bettagate/internal/domain/guardrail"
	"github.com/betta-labs/bettagate/internal/observability/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RuleLister abstracts fetching all persisted guardrail rules.
type RuleLister interface {
	ListAll(ctx context.Context) ([]*domainGuard.GuardrailRule, error)
}

// StartGuardrailWatcher listens on PostgreSQL channel bettagate_guardrail_changed
// and atomically reloads all active guardrail rules across every gateway replica
// whenever rules are inserted, updated, or deleted.
func StartGuardrailWatcher(ctx context.Context, pool *pgxpool.Pool, lister RuleLister, engine Engine) error {
	if pool == nil || lister == nil || engine == nil {
		return fmt.Errorf("guardrail watcher: pool, lister, and engine are required")
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			conn, err := pool.Acquire(ctx)
			if err != nil {
				select {
				case <-ctx.Done():
					return
				case <-time.After(3 * time.Second):
					continue
				}
			}

			if _, err = conn.Exec(ctx, "LISTEN bettagate_guardrail_changed"); err != nil {
				conn.Release()
				select {
				case <-ctx.Done():
					return
				case <-time.After(3 * time.Second):
					continue
				}
			}

			logger.Info(ctx, "guardrail watcher: listening on bettagate_guardrail_changed")

			for {
				_, err := conn.Conn().WaitForNotification(ctx)
				if err != nil {
					conn.Release()
					break
				}
				rules, listErr := lister.ListAll(ctx)
				if listErr != nil {
					logger.Warn(ctx, "guardrail watcher: failed to reload rules", logger.Err(listErr))
					continue
				}
				engine.ReplaceRules(rules)
				logger.Info(ctx, "guardrail watcher: reloaded active rules", logger.Int("count", len(rules)))
			}
		}
	}()

	return nil
}
