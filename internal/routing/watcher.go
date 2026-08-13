package routing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	"github.com/betta-labs/bettagate/internal/observability/logger"
)

// RoutingRuleNotifyPayload matches the JSON string payload emitted by PostgreSQL
// NOTIFY bettagate_routing_changed trigger in Migration 000011.
type RoutingRuleNotifyPayload struct {
	RuleID     string `json:"rule_id"`
	OrgID      string `json:"org_id"`
	MatchModel string `json:"match_model"`
}

// RuleGetter abstracts fetching a routing rule by ID.
type RuleGetter interface {
	GetByID(ctx context.Context, id string) (*domainRouting.Rule, error)
}

// StartRoutingWatcher acquires a connection from the PG pool, issues LISTEN bettagate_routing_changed,
// and continuously updates the in-memory Resolver in real-time (~10ms) when routing rules are created,
// updated, or deleted. It reconnects automatically on connection drops until ctx is cancelled.
func StartRoutingWatcher(ctx context.Context, pool *pgxpool.Pool, getter RuleGetter, resolver Resolver) error {
	if pool == nil || getter == nil || resolver == nil {
		return fmt.Errorf("routing watcher: pool, getter, and resolver are required")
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

			_, err = conn.Exec(ctx, "LISTEN bettagate_routing_changed")
			if err != nil {
				conn.Release()
				select {
				case <-ctx.Done():
					return
				case <-time.After(3 * time.Second):
					continue
				}
			}

			logger.Info(ctx, "routing watcher: listening for real-time rule notifications on bettagate_routing_changed")

			for {
				notification, err := conn.Conn().WaitForNotification(ctx)
				if err != nil {
					conn.Release()
					break // Exit inner loop to re-acquire connection
				}

				if notification == nil || notification.Payload == "" {
					continue
				}

				var payload RoutingRuleNotifyPayload
				if err := json.Unmarshal([]byte(notification.Payload), &payload); err != nil {
					logger.Warn(ctx, "routing watcher: invalid JSON notification payload", logger.String("payload", notification.Payload))
					continue
				}

				if payload.RuleID == "" {
					continue
				}

				// Fetch updated rule state from database
				rule, err := getter.GetByID(ctx, payload.RuleID)
				if err != nil || rule == nil || rule.Status != "active" {
					// Rule was deleted or disabled: unregister from MemoryResolver
					if payload.OrgID != "" && payload.MatchModel != "" {
						resolver.UnregisterRule(payload.OrgID, payload.MatchModel)
						logger.Info(ctx, "routing watcher: unregistered deleted/inactive rule",
							logger.String("org_id", payload.OrgID),
							logger.String("match_model", payload.MatchModel),
						)
					}
					continue
				}

				// Re-register active rule in MemoryResolver
				targets := BuildRouteTargets(rule.Targets)
				resolver.RegisterRule(rule, targets)
				logger.Info(ctx, "routing watcher: reloaded active rule in real-time",
					logger.String("rule_id", rule.ID),
					logger.String("org_id", rule.OrgID),
					logger.String("match_model", rule.MatchModel),
				)
			}
		}
	}()

	return nil
}
