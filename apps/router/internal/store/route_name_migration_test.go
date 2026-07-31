package store

import (
	"context"
	"strings"
	"testing"
)

func TestMigration_route_name_constraint_round_trips_and_matches_routing(t *testing.T) {
	// Given
	pool := integrationPool(t)
	ctx := context.Background()
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM mcp_routes`); err != nil {
			t.Errorf("clean route fixtures: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down: %v", err)
	}

	// When
	_, oldInsertErr := pool.Exec(ctx, `INSERT INTO mcp_routes (id, slug, display_name, upstream_url, upstream_auth_mode) VALUES ('11111111-1111-4111-8111-111111111111', 'a', 'A', 'https://example.test/mcp', 'none')`)
	_, upErr := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.up.sql"))

	// Then
	if oldInsertErr == nil {
		t.Fatal("pre-migration constraint accepted one-character MCP name")
	}
	if upErr != nil {
		t.Fatalf("migrate 000003 up: %v", upErr)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO mcp_routes (id, slug, display_name, upstream_url, upstream_auth_mode) VALUES ('22222222-2222-4222-8222-222222222222', 'a', 'A', 'https://example.test/mcp', 'none')`); err != nil {
		t.Fatalf("post-migration constraint rejected one-character MCP name: %v", err)
	}
	for _, invalid := range []struct {
		id   string
		slug string
	}{
		{id: "33333333-3333-4333-8333-333333333333", slug: "admin"},
		{id: "44444444-4444-4444-8444-444444444444", slug: "Upper"},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO mcp_routes (id, slug, display_name, upstream_url, upstream_auth_mode) VALUES ($1, $2, 'Invalid', 'https://example.test/mcp', 'none')`, invalid.id, invalid.slug); err == nil {
			t.Fatalf("post-migration constraint accepted unroutable MCP name %q", invalid.slug)
		}
	}
	_, downErr := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql"))
	if downErr == nil {
		t.Fatal("down migration accepted a one-character MCP name")
	}
	if !strings.Contains(downErr.Error(), "22222222-2222-4222-8222-222222222222") || strings.Contains(downErr.Error(), "'a'") {
		t.Fatalf("down migration error must contain only the conflicting ID: %v", downErr)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM mcp_routes WHERE id = '22222222-2222-4222-8222-222222222222'`); err != nil {
		t.Fatalf("remove one-character route: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down after resolving conflict: %v", err)
	}
}

func TestMigration_route_name_constraint_rejects_reserved_legacy_rows_without_leaking_names(t *testing.T) {
	// Given
	pool := integrationPool(t)
	ctx := context.Background()
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM mcp_routes`); err != nil {
			t.Errorf("clean route fixtures: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down: %v", err)
	}
	id := "55555555-5555-4555-8555-555555555555"
	if _, err := pool.Exec(ctx, `INSERT INTO mcp_routes (id, slug, display_name, upstream_url, upstream_auth_mode) VALUES ($1, 'admin', 'Reserved', 'https://example.test/mcp', 'none')`, id); err != nil {
		t.Fatalf("insert legacy reserved route: %v", err)
	}

	// When
	_, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.up.sql"))

	// Then
	if err == nil {
		t.Fatal("migration accepted reserved legacy route")
	}
	if !strings.Contains(err.Error(), id) || strings.Contains(err.Error(), "admin") {
		t.Fatalf("migration error must contain only the conflicting ID: %v", err)
	}
}

func TestMigration_route_name_constraint_preserves_valid_current_rows(t *testing.T) {
	// Given
	pool := integrationPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down: %v", err)
	}
	const routeID = "66666666-6666-4666-8666-666666666666"
	if _, err := pool.Exec(ctx, `INSERT INTO mcp_routes (id, slug, display_name, upstream_url, upstream_auth_mode) VALUES ($1, 'weather', 'Weather', 'https://example.test/mcp', 'none')`, routeID); err != nil {
		t.Fatalf("insert valid current route: %v", err)
	}

	// When
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.up.sql")); err != nil {
		t.Fatalf("migrate 000003 up: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.down.sql")); err != nil {
		t.Fatalf("migrate 000003 down again: %v", err)
	}

	// Then
	var slug string
	if err := pool.QueryRow(ctx, `SELECT slug FROM mcp_routes WHERE id = $1`, routeID).Scan(&slug); err != nil || slug != "weather" {
		t.Fatalf("current route after migration round trip = %q, err=%v", slug, err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM mcp_routes WHERE id = $1`, routeID); err != nil {
		t.Fatalf("remove current route fixture: %v", err)
	}
	if _, err := pool.Exec(ctx, migrationSQL(t, "000003_routable_mcp_names.up.sql")); err != nil {
		t.Fatalf("restore 000003 after round trip: %v", err)
	}
}
