package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		if os.Getenv("MCP_ROUTER_REQUIRE_POSTGRES_TESTS") == "1" {
			t.Fatal("TEST_DATABASE_URL is required when PostgreSQL integration tests are requested")
		}
		t.Skip("TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}
	pool, err := OpenPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("open integration pool: %v", err)
	}
	t.Cleanup(pool.Close)
	resetSchema(t, pool)
	return pool
}

func resetSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000002_rewrite_rule_invariants.down.sql")); err != nil {
		t.Fatalf("migrate 000002 down: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000001_initial.down.sql")); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000001_initial.up.sql")); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000002_rewrite_rule_invariants.up.sql")); err != nil {
		t.Fatalf("migrate 000002 up: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.up.sql")); err != nil {
		t.Fatalf("migrate 000003 up: %v", err)
	}
}

func migrationSQL(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("..", "..", "migrations", name)
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration %s: %v", name, err)
	}
	return string(contents)
}

func TestMigration_round_trips_down_and_up(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000002_rewrite_rule_invariants.down.sql")); err != nil {
		t.Fatalf("migrate 000002 down: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000001_initial.down.sql")); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	var missing *string
	if err := pool.QueryRow(ctx, `SELECT to_regclass('public.mcp_routes')::text`).Scan(&missing); err != nil {
		t.Fatalf("inspect dropped schema: %v", err)
	}
	if missing != nil {
		t.Fatalf("mcp_routes still exists after down migration: %q", *missing)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000001_initial.up.sql")); err != nil {
		t.Fatalf("migrate up again: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000002_rewrite_rule_invariants.up.sql")); err != nil {
		t.Fatalf("migrate 000002 up again: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.up.sql")); err != nil {
		t.Fatalf("migrate 000003 up again: %v", err)
	}
}
