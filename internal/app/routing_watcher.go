package app

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/betta-labs/bettagate/internal/observability/logger"
	repoPostgres "github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/betta-labs/bettagate/internal/routing"
)

// routingChange is the payload broadcast by the routing_rules NOTIFY trigger.
type routingChange struct {
	RuleID     string `json:"rule_id"`
	OrgID      string `json:"org_id"`
	MatchModel string `json:"match_model"`
}

// startRoutingWatcher subscribes to routing rule changes via PostgreSQL
// LISTEN/NOTIFY and hot-reloads the in-memory resolver, so multi-instance
// deployments stay consistent without restarts. It exits when ctx is
// cancelled or the process terminates.
func startRoutingWatcher(ctx context.Context, dbPool *pgxpool.Pool, routingRepo *repoPostgres.RoutingRepository, resolver *routing.MemoryResolver, log *logger.Logger) {
	if dbPool == nil || routingRepo == nil || resolver == nil {
		return
	}
	go func() {
		conn, err := dbPool.Acquire(ctx)
		if err != nil {
			log.Warn("routing watcher: could not acquire connection", logger.Err(err))
			return
		}
		defer conn.Release()

		if _, err := conn.Exec(ctx, "LISTEN bettagate_routing_changed"); err != nil {
			log.Warn("routing watcher: LISTEN failed", logger.Err(err))
			return
		}
		log.Info("routing watcher started (PG LISTEN/NOTIFY)")

		for {
			notification, err := conn.Conn().WaitForNotification(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				continue
			}
			var change routingChange
			if json.Unmarshal([]byte(notification.Payload), &change) != nil || change.RuleID == "" {
				continue
			}
			reloadRoutingRule(ctx, routingRepo, resolver, change)
		}
	}()
}

func reloadRoutingRule(ctx context.Context, routingRepo *repoPostgres.RoutingRepository, resolver *routing.MemoryResolver, change routingChange) {
	rule, err := routingRepo.GetByID(ctx, change.RuleID)
	if err != nil || rule == nil {
		// Deleted or missing: drop the in-memory route so the change applies.
		if change.OrgID != "" && change.MatchModel != "" {
			resolver.UnregisterRule(change.OrgID, change.MatchModel)
		}
		return
	}
	resolver.RegisterRule(rule, routing.BuildRouteTargets(rule.Targets))
}
