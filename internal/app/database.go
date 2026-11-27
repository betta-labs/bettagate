package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/betta-labs/bettagate/internal/config"
	"github.com/betta-labs/bettagate/internal/observability/logger"
)

// requireDatabase reports whether the given environment treats Postgres as a
// hard dependency. production and staging must fail fast on connection errors;
// development/test may continue in a degraded mode for local experimentation.
func requireDatabase(env string) bool {
	switch env {
	case "production", "staging":
		return true
	default:
		return false
	}
}

// openDatabase parses the configured DSN, opens a pool, pings it, and runs
// auto-migrations. Behaviour on failure:
//
//   - production / staging: returns a non-nil error (caller must not start servers)
//   - development / test:   logs a warning and returns (nil, nil) so the process
//     can still boot in degraded mode (no auth, no persistence)
func openDatabase(ctx context.Context, cfg *config.Config, log *logger.Logger) (*pgxpool.Pool, error) {
	if cfg.Database.URL == "" {
		if requireDatabase(cfg.App.Env) {
			return nil, fmt.Errorf("app: database URL is required in %s (set BG_DATABASE_URL)", cfg.App.Env)
		}
		log.Warn("no database URL configured; running in degraded mode without persistence or API-key auth")
		return nil, nil
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.Database.URL)
	if err != nil {
		if requireDatabase(cfg.App.Env) {
			return nil, fmt.Errorf("app: invalid database URL: %w", err)
		}
		log.Warn("invalid database URL; running in degraded mode", logger.Err(err))
		return nil, nil
	}

	poolCfg.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolCfg.MinConns = int32(cfg.Database.MaxIdleConns)
	if cfg.Database.ConnMaxLifetime > 0 {
		poolCfg.MaxConnLifetime = cfg.Database.ConnMaxLifetime
	}

	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(connectCtx, poolCfg)
	if err != nil {
		if requireDatabase(cfg.App.Env) {
			return nil, fmt.Errorf("app: postgres connection failed: %w", err)
		}
		log.Warn("postgres connection failed; running in degraded mode without DB", logger.Err(err))
		return nil, nil
	}

	pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
	defer pingCancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		if requireDatabase(cfg.App.Env) {
			return nil, fmt.Errorf("app: postgres ping failed: %w", err)
		}
		log.Warn("postgres ping failed; running in degraded mode without DB", logger.Err(err))
		return nil, nil
	}

	log.Info("postgres database pool connected",
		logger.Int("max_conns", cfg.Database.MaxOpenConns),
		logger.Int("min_conns", cfg.Database.MaxIdleConns),
	)

	runAutoMigrations(ctx, pool, log)
	return pool, nil
}

// runAutoMigrations applies the bundled SQL migration files best-effort.
// Failures are logged but do not abort startup so existing deployments with
// already-applied schemas keep working. Prefer a formal migration tool for
// production schema evolution when the project matures further.
func runAutoMigrations(ctx context.Context, pool *pgxpool.Pool, log *logger.Logger) {
	migrationFiles := []string{
		"migrations/000001_init.up.sql",
		"migrations/000002_add_apikey_governance.up.sql",
		"migrations/000003_add_apikey_concurrency.up.sql",
		"migrations/000004_add_project_members.up.sql",
		"migrations/000005_architecture_alignment.up.sql",
		"migrations/000006_guardrail_notify.up.sql",
		"migrations/000007_provider_notify.up.sql",
	}

	for _, file := range migrationFiles {
		content, err := os.ReadFile(file)
		if err != nil {
			content, err = os.ReadFile("/app/" + file)
			if err != nil {
				continue
			}
		}

		sqlStr := strings.ReplaceAll(string(content), "-- +goose Up", "")
		if _, err := pool.Exec(ctx, sqlStr); err != nil {
			log.Warn("auto migration statement result", logger.String("file", file), logger.Err(err))
		} else {
			log.Info("auto migration applied successfully", logger.String("file", file))
		}
	}

	// Ensure UNIQUE constraint on provider_credentials(provider_id) for ON CONFLICT upsert.
	_, _ = pool.Exec(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS provider_credentials_provider_id_key ON provider_credentials (provider_id)`)
}
