// Package testutil provides helpers for integration tests that need Postgres.
package testutil

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/webhookbox/webhookbox/backend/internal/database"
)

var migrateOnce sync.Mutex

// DB returns a pool on TEST_DATABASE_URL with a freshly migrated, empty
// schema. The test is skipped when TEST_DATABASE_URL is not set.
// Tests using it must not run in parallel across packages against the same
// database (go test -p 1).
func DB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, url, 5)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	migrateOnce.Lock()
	defer migrateOnce.Unlock()
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}
