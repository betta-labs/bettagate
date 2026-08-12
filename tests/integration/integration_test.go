package integration

import (
	"testing"

	"github.com/betta-labs/bettagate/internal/app"
	"github.com/betta-labs/bettagate/internal/config"
)

// TestAppBootsWithoutDatabase is a wiring smoke test: app.New must succeed in
// dev mode without Postgres/Redis and construct the full data-plane/admin
// stacks (auth, rate limit, quota, pipeline, price lookup, budget cache,
// routers) without nil-pointer or configuration regressions.
func TestAppBootsWithoutDatabase(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.App.Env = "development"
	cfg.Database.URL = "" // in-memory / no-DB dev mode

	application, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New failed: %v", err)
	}
	if application == nil {
		t.Fatal("app.New returned nil application")
	}
}

// TestAppBootsWithInvalidDatabaseURL ensures wiring degrades gracefully when
// the configured database is unreachable instead of crashing at startup.
func TestAppBootsWithInvalidDatabaseURL(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.App.Env = "development"
	cfg.Database.URL = "postgres://user:pass@127.0.0.1:1/bettagate?sslmode=disable"

	application, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New failed: %v", err)
	}
	if application == nil {
		t.Fatal("app.New returned nil application")
	}
}
