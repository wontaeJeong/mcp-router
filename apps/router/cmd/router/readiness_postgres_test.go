package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var readinessSchemaCounter atomic.Uint64

func Test_PostgresIntegrationSentinel(t *testing.T) {
	// Given
	pool := readinessIntegrationPool(t)

	// When
	err := pool.Ping(context.Background())

	// Then
	if err != nil {
		t.Fatalf("ping PostgreSQL integration database: %v", err)
	}
}

func TestReadyHandler_reports_database_schema_state(t *testing.T) {
	tests := []struct {
		name       string
		prepare    func(*testing.T, *pgxpool.Pool)
		wantStatus int
	}{
		{
			name:       "unmigrated database is unavailable",
			prepare:    func(*testing.T, *pgxpool.Pool) {},
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "version one database is unavailable",
			prepare: func(t *testing.T, pool *pgxpool.Pool) {
				applyReadinessMigration(t, pool, "000001_initial.up.sql")
				recordReadinessMigration(t, pool, "000001_initial.up.sql")
			},
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "version two database is unavailable",
			prepare: func(t *testing.T, pool *pgxpool.Pool) {
				applyReadinessMigrations(t, pool,
					"000001_initial.up.sql",
					"000002_rewrite_rule_invariants.up.sql",
				)
			},
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "version three database is ready",
			prepare: func(t *testing.T, pool *pgxpool.Pool) {
				applyReadinessMigrations(t, pool,
					"000001_initial.up.sql",
					"000002_rewrite_rule_invariants.up.sql",
					"000003_routable_mcp_names.up.sql",
				)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "version three database missing required table is unavailable",
			prepare: func(t *testing.T, pool *pgxpool.Pool) {
				applyReadinessMigrations(t, pool,
					"000001_initial.up.sql",
					"000002_rewrite_rule_invariants.up.sql",
					"000003_routable_mcp_names.up.sql",
				)
				if _, err := pool.Exec(context.Background(), "DROP TABLE audit_events"); err != nil {
					t.Fatalf("drop required table: %v", err)
				}
			},
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given
			pool := readinessIntegrationPool(t)
			test.prepare(t, pool)
			request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			response := httptest.NewRecorder()

			// When
			readyHandler(pool).ServeHTTP(response, request)

			// Then
			if response.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d", test.wantStatus, response.Code)
			}
		})
	}
}

func readinessIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		if os.Getenv("MCP_ROUTER_REQUIRE_POSTGRES_TESTS") == "1" {
			t.Fatal("TEST_DATABASE_URL is required when PostgreSQL integration tests are requested")
		}
		t.Skip("TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}

	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL admin pool: %v", err)
	}
	schema := fmt.Sprintf("router_readiness_%d_%d", os.Getpid(), readinessSchemaCounter.Add(1))
	identifier := pgx.Identifier{schema}.Sanitize()
	if _, err := adminPool.Exec(ctx, "CREATE SCHEMA "+identifier); err != nil {
		adminPool.Close()
		t.Fatalf("create readiness schema: %v", err)
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		adminPool.Close()
		t.Fatalf("parse PostgreSQL configuration: %v", err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		adminPool.Close()
		t.Fatalf("open readiness pool: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := adminPool.Exec(context.Background(), "DROP SCHEMA "+identifier+" CASCADE"); err != nil {
			t.Errorf("drop readiness schema: %v", err)
		}
		adminPool.Close()
	})
	return pool
}

func applyReadinessMigrations(t *testing.T, pool *pgxpool.Pool, names ...string) {
	t.Helper()
	for _, name := range names {
		applyReadinessMigration(t, pool, name)
		recordReadinessMigration(t, pool, name)
	}
}

func applyReadinessMigration(t *testing.T, pool *pgxpool.Pool, name string) {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
	if err != nil {
		t.Fatalf("read migration %s: %v", name, err)
	}
	if _, err := pool.Exec(context.Background(), string(contents)); err != nil {
		t.Fatalf("apply migration %s: %v", name, err)
	}
}

func recordReadinessMigration(t *testing.T, pool *pgxpool.Pool, name string) {
	t.Helper()
	const createMigrations = `CREATE TABLE IF NOT EXISTS schema_migrations (
		name TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`
	if _, err := pool.Exec(context.Background(), createMigrations); err != nil {
		t.Fatalf("create migration ledger: %v", err)
	}
	if _, err := pool.Exec(context.Background(), "INSERT INTO schema_migrations (name) VALUES ($1)", name); err != nil {
		t.Fatalf("record migration %s: %v", name, err)
	}
}
