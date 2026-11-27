package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/betta-labs/bettagate/internal/observability/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type providerNotifyPayload struct {
	ProviderID string `json:"provider_id"`
}

// StartProviderWatcher listens on PostgreSQL channel bettagate_provider_changed
// and invokes onInvalidate across every gateway replica whenever provider
// settings (base_url, metadata/outbound_proxy, status) or encrypted credentials change.
func StartProviderWatcher(ctx context.Context, pool *pgxpool.Pool, onInvalidate func(providerID string)) error {
	if pool == nil || onInvalidate == nil {
		return fmt.Errorf("provider watcher: pool and onInvalidate callback are required")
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

			if _, err = conn.Exec(ctx, "LISTEN bettagate_provider_changed"); err != nil {
				conn.Release()
				select {
				case <-ctx.Done():
					return
				case <-time.After(3 * time.Second):
					continue
				}
			}

			logger.Info(ctx, "provider watcher: listening on bettagate_provider_changed")

			for {
				notif, err := conn.Conn().WaitForNotification(ctx)
				if err != nil {
					conn.Release()
					break
				}
				var payload providerNotifyPayload
				if uerr := json.Unmarshal([]byte(notif.Payload), &payload); uerr == nil && payload.ProviderID != "" {
					onInvalidate(payload.ProviderID)
				}
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(1 * time.Second):
			}
		}
	}()

	return nil
}
