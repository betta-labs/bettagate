package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/config"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/redisclient"
	repoPostgres "github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

type checkStatus string

const (
	statusPass checkStatus = "PASS"
	statusWarn checkStatus = "WARN"
	statusFail checkStatus = "FAIL"
)

type doctorCheck struct {
	Name   string      `json:"name"`
	Status checkStatus `json:"status"`
	Detail string      `json:"detail"`
}

// RunDoctor executes BettaGate configuration, security, Redis, PostgreSQL,
// schema migration, and provider credential/proxy diagnostics without binding
// HTTP ports. Returns 0 when healthy (or warnings only) and 1 on failures.
func RunDoctor(ctx context.Context, args []string, out io.Writer) int {
	jsonOut := false
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
		}
	}

	var checks []doctorCheck
	add := func(name string, st checkStatus, detail string) {
		checks = append(checks, doctorCheck{Name: name, Status: st, Detail: detail})
	}

	cfg, err := config.Load()
	if err != nil {
		add("config", statusFail, fmt.Sprintf("failed to load configuration: %v", err))
		return printDoctorReport(out, checks, jsonOut)
	}
	if err := cfg.Validate(); err != nil {
		add("config", statusFail, fmt.Sprintf("validation failed: %v", err))
	} else {
		add("config", statusPass, fmt.Sprintf("env=%s gateway=%s admin=%s", cfg.App.Env, cfg.Server.GatewayAddr, cfg.Server.AdminAddr))
	}

	// Security posture checks (never print raw secrets).
	secretLen := len(cfg.Security.MasterSecret)
	if cfg.Security.MasterSecret == "" || strings.Contains(cfg.Security.MasterSecret, "default-master-secret") {
		if cfg.App.Env == "production" {
			add("security.master_secret", statusFail, "default or empty master secret is unsafe in production")
		} else {
			add("security.master_secret", statusWarn, fmt.Sprintf("using non-production master secret (len=%d)", secretLen))
		}
	} else if secretLen < 32 {
		add("security.master_secret", statusWarn, fmt.Sprintf("master secret length=%d (<32 recommended)", secretLen))
	} else {
		add("security.master_secret", statusPass, fmt.Sprintf("configured (len=%d)", secretLen))
	}

	if strings.TrimSpace(os.Getenv("BG_ADMIN_TOKEN")) == "" && strings.TrimSpace(os.Getenv("GITHUB_CLIENT_ID")) == "" && strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")) == "" && strings.TrimSpace(os.Getenv("OIDC_CLIENT_ID")) == "" {
		if cfg.App.Env == "production" {
			add("security.admin_auth", statusWarn, "neither BG_ADMIN_TOKEN nor OAuth/OIDC SSO env vars are configured")
		} else {
			add("security.admin_auth", statusPass, "dev mode auth active (mock SSO allowed in development)")
		}
	} else {
		add("security.admin_auth", statusPass, "admin authentication configured")
	}

	// Redis check (graceful fallback if unavailable).
	if strings.TrimSpace(cfg.Redis.URL) == "" {
		add("redis", statusWarn, "BG_REDIS_URL not configured (running with in-memory rate limits)")
	} else {
		rc := redisclient.NewClientWithConfig(cfg.Redis.URL, cfg.Redis.Password, cfg.Redis.DB, cfg.Redis.PoolSize)
		if rc == nil {
			add("redis", statusWarn, fmt.Sprintf("invalid redis configuration (%s)", config.MaskURLSecret(cfg.Redis.URL)))
		} else {
			rctx, cancel := context.WithTimeout(ctx, 2*time.Second)
			if rerr := rc.Ping(rctx); rerr != nil {
				add("redis", statusWarn, fmt.Sprintf("unreachable (%s): %v (in-memory fallback active)", config.MaskURLSecret(cfg.Redis.URL), rerr))
			} else {
				add("redis", statusPass, fmt.Sprintf("connected (%s)", config.MaskURLSecret(cfg.Redis.URL)))
			}
			cancel()
			_ = rc.Close()
		}
	}

	// PostgreSQL connectivity, schema migrations, and provider secret decryption check.
	if strings.TrimSpace(cfg.Database.URL) == "" {
		add("database", statusFail, "BG_DATABASE_URL is empty")
		return printDoctorReport(out, checks, jsonOut)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(dbCtx, cfg.Database.URL)
	if err != nil {
		add("database", statusFail, fmt.Sprintf("connect failed (%s): %v", config.MaskURLSecret(cfg.Database.URL), err))
		return printDoctorReport(out, checks, jsonOut)
	}
	defer pool.Close()

	if err := pool.Ping(dbCtx); err != nil {
		add("database", statusFail, fmt.Sprintf("ping failed (%s): %v", config.MaskURLSecret(cfg.Database.URL), err))
		return printDoctorReport(out, checks, jsonOut)
	}
	add("database", statusPass, fmt.Sprintf("connected (%s)", config.MaskURLSecret(cfg.Database.URL)))

	var migVersion int64
	var migDirty bool
	if err := pool.QueryRow(dbCtx, "SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&migVersion, &migDirty); err != nil {
		add("database.migrations", statusWarn, fmt.Sprintf("could not inspect schema_migrations: %v", err))
	} else if migDirty {
		add("database.migrations", statusFail, fmt.Sprintf("schema_migrations version=%d is DIRTY", migVersion))
	} else {
		add("database.migrations", statusPass, fmt.Sprintf("version=%d clean=true", migVersion))
	}

	provRepo := repoPostgres.NewProviderRepository(pool, cfg.Security.MasterSecret)
	provs, err := provRepo.ListAll(dbCtx)
	if err != nil {
		add("providers", statusWarn, fmt.Sprintf("failed to list providers: %v", err))
	} else {
		decryptErrs := 0
		proxyErrs := 0
		for _, p := range provs {
			if p.HasAPIKey {
				if _, kerr := provRepo.GetDecryptedAPIKey(dbCtx, p.ID); kerr != nil {
					decryptErrs++
				}
			}
			if p.Metadata != nil {
				if proxyURL, ok := p.Metadata[provider.MetadataOutboundProxy].(string); ok && strings.TrimSpace(proxyURL) != "" {
					if _, perr := provider.ParseAndBuildHTTPClient(proxyURL, 5*time.Second); perr != nil {
						proxyErrs++
					}
				}
			}
		}
		switch {
		case decryptErrs > 0:
			add("providers", statusFail, fmt.Sprintf("total=%d, credential_decrypt_errors=%d (check BG_SECURITY_MASTER_SECRET)", len(provs), decryptErrs))
		case proxyErrs > 0:
			add("providers", statusFail, fmt.Sprintf("total=%d, invalid_outbound_proxy_count=%d", len(provs), proxyErrs))
		default:
			add("providers", statusPass, fmt.Sprintf("total=%d, credentials and proxy configs verified", len(provs)))
		}
	}

	return printDoctorReport(out, checks, jsonOut)
}

func printDoctorReport(out io.Writer, checks []doctorCheck, jsonOut bool) int {
	hasFail := false
	for _, c := range checks {
		if c.Status == statusFail {
			hasFail = true
			break
		}
	}

	if jsonOut {
		_ = json.NewEncoder(out).Encode(map[string]any{
			"healthy": !hasFail,
			"checks":  checks,
		})
	} else {
		_, _ = fmt.Fprintln(out, "BettaGate Doctor Diagnostics")
		_, _ = fmt.Fprintln(out, "----------------------------")
		for _, c := range checks {
			_, _ = fmt.Fprintf(out, "[%s] %-24s %s\n", c.Status, c.Name, c.Detail)
		}
	}

	if hasFail {
		return 1
	}
	return 0
}
