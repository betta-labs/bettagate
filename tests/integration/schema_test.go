package integration

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	domainApp "github.com/betta-labs/bettagate/internal/domain/application"
	repoPostgres "github.com/betta-labs/bettagate/internal/repository/postgres"
)

// TestSchemaMatchesCode exercises the key repository read paths against a real
// Postgres (when reachable) so schema/code drift — e.g. guardrail_rules vs
// guardrails, budgets.monthly_limit_usd vs max_budget_usd — fails loudly at
// test time instead of 42P01/42P22 at runtime.
//
// It skips when no database is reachable, so `go test ./...` still works in
// environments without Postgres (ci.yml). The e2e workflow starts the compose
// stack before running tests, so this check runs for real there.
func TestSchemaMatchesCode(t *testing.T) {
	dsn := os.Getenv("BG_TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://bettagate:bettagate@localhost:5432/bettagate?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("no database reachable, skipping schema smoke test: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Skipf("database not reachable, skipping schema smoke test: %v", err)
	}

	guardrails := repoPostgres.NewGuardrailRepository(pool)
	webhooks := repoPostgres.NewWebhookRepository(pool)
	budgets := repoPostgres.NewBudgetRepository(pool)
	providers := repoPostgres.NewProviderRepository(pool, "test-master-secret-32-bytes-long!!")
	applications := repoPostgres.NewApplicationRepository(pool)

	defaultOrg := "00000000-0000-0000-0000-000000000001"
	checks := []struct {
		name string
		run  func() error
	}{
		{"guardrail list", func() error {
			_, err := guardrails.ListAll(ctx)
			return err
		}},
		{"webhook list", func() error {
			_, err := webhooks.ListAll(ctx)
			return err
		}},
		{"budget get", func() error {
			_, err := budgets.GetByOrgID(ctx, defaultOrg)
			return err
		}},
		{"provider list", func() error {
			_, err := providers.ListByOrgID(ctx, defaultOrg)
			return err
		}},
		{"provider get by id (missing FROM-clause regression)", func() error {
			// GetByID is on the hot path (provider lookup on every request);
			// it previously broke with 42P01 after the has_api_key subquery.
			_, err := providers.GetByID(ctx, defaultOrg)
			if err != nil && (strings.Contains(err.Error(), "42P01") ||
				strings.Contains(err.Error(), "missing FROM-clause")) {
				return err
			}
			return nil
		}},
		{"usage_events.model_id is text (model-name ledger)", func() error {
			// model_id stores the upstream model NAME (e.g. deepseek-v4-flash);
			// a UUID column silently NULLs every insert via the repo's regex.
			var typ string
			if err := pool.QueryRow(ctx,
				`SELECT data_type FROM information_schema.columns
				 WHERE table_name = 'usage_events' AND column_name = 'model_id'`,
			).Scan(&typ); err != nil {
				return err
			}
			if typ != "text" {
				return fmt.Errorf("usage_events.model_id is %s, want text", typ)
			}
			return nil
		}},
		{"application create roundtrip (INSERT column mismatch regression)", func() error {
			app := &domainApp.Application{
				OrgID:            defaultOrg,
				Name:             fmt.Sprintf("schema-test-%d", time.Now().UnixNano()),
				Status:           "active",
				MonthlyBudgetUSD: new(float64),
			}
			if err := applications.Create(ctx, app); err != nil {
				return err
			}
			if _, err := applications.GetByID(ctx, app.ID); err != nil {
				return err
			}
			return applications.Delete(ctx, app.ID)
		}},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			if err := c.run(); err != nil {
				t.Fatalf("schema/code drift: %v", err)
			}
		})
	}
}
