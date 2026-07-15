package store

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/rewrite"
)

const testOperationJSON = `[{"op":"set","path":"/params/value","value":"ok"}]`

func TestRewriteRuleStore_orders_and_propagates_created_at(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	routeID := insertTestRoute(t, pool)
	created := []struct {
		id        string
		priority  int
		createdAt time.Time
	}{
		{id: "33333333-3333-4333-8333-333333333333", priority: 10, createdAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
		{id: "22222222-2222-4222-8222-222222222222", priority: 10, createdAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{id: "11111111-1111-4111-8111-111111111111", priority: 5, createdAt: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)},
	}
	for _, rule := range created {
		if _, err := pool.Exec(ctx, `INSERT INTO rewrite_rules (id, route_id, name, priority, operations, created_at) VALUES ($1, $2, $3, $4, $5, $6)`, rule.id, routeID, "rule "+rule.id, rule.priority, testOperationJSON, rule.createdAt); err != nil {
			t.Fatalf("insert rule: %v", err)
		}
	}

	rules, err := NewRewriteRuleStore(pool).ListEnabledByRouteID(ctx, routeID)

	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	wantIDs := []string{created[2].id, created[1].id, created[0].id}
	for index, wantID := range wantIDs {
		if rules[index].ID != wantID || rules[index].CreatedAt.IsZero() {
			t.Fatalf("rule[%d] = %#v, want ID %s and creation time", index, rules[index], wantID)
		}
	}
}

func TestRewriteRuleStore_enforces_name_and_priority_invariants(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	routeID := insertTestRoute(t, pool)
	store := NewRewriteRuleStore(pool)
	operation := []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/value", Value: []byte(`"ok"`)}}

	first, err := store.Create(ctx, admin.RewriteRuleWrite{RouteID: routeID, Name: "  Alpha  ", Priority: 0, Operations: operation})
	if err != nil || first.Name != "Alpha" {
		t.Fatalf("create trimmed rule = %#v, err = %v", first, err)
	}
	if _, err := store.Create(ctx, admin.RewriteRuleWrite{RouteID: routeID, Name: "Alpha", Priority: 1_000_000, Operations: operation}); !errors.Is(err, admin.ErrConflict) {
		t.Fatalf("duplicate error = %v, want conflict", err)
	}
	if _, err := store.Create(ctx, admin.RewriteRuleWrite{RouteID: routeID, Name: "alpha", Priority: 1_000_000, Operations: operation}); err != nil {
		t.Fatalf("case-sensitive name rejected: %v", err)
	}
	for _, invalid := range []admin.RewriteRuleWrite{
		{RouteID: routeID, Name: " ", Priority: 1, Operations: operation},
		{RouteID: routeID, Name: "negative", Priority: -1, Operations: operation},
		{RouteID: routeID, Name: "large", Priority: 1_000_001, Operations: operation},
	} {
		if _, err := store.Create(ctx, invalid); err == nil {
			t.Fatalf("invalid write accepted: %+v", invalid)
		}
	}
}

func TestRewriteRuleStore_rejects_concurrent_trimmed_duplicates(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	routeID := insertTestRoute(t, pool)
	store := NewRewriteRuleStore(pool)
	operation := []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/value", Value: []byte(`"ok"`)}}
	errorsByWrite := make(chan error, 2)
	var wait sync.WaitGroup
	for _, name := range []string{"same", " same "} {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, err := store.Create(ctx, admin.RewriteRuleWrite{RouteID: routeID, Name: name, Priority: 1, Operations: operation})
			errorsByWrite <- err
		}()
	}
	wait.Wait()
	close(errorsByWrite)

	var successes, conflicts int
	for err := range errorsByWrite {
		if err == nil {
			successes++
		} else if errors.Is(err, admin.ErrConflict) {
			conflicts++
		} else {
			t.Fatalf("unexpected create error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes = %d, conflicts = %d, want 1 each", successes, conflicts)
	}
}

func TestMigration_rejects_conflicts_with_only_sorted_ids(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, migrationSQL(t, "000002_rewrite_rule_invariants.down.sql")); err != nil {
		t.Fatalf("migrate 000002 down: %v", err)
	}
	routeID := insertTestRoute(t, pool)
	ids := []string{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}
	for index, id := range ids {
		if _, err := pool.Exec(ctx, `INSERT INTO rewrite_rules (id, route_id, name, operations) VALUES ($1, $2, $3, $4)`, id, routeID, []string{" duplicate ", "duplicate"}[index], testOperationJSON); err != nil {
			t.Fatalf("insert conflict fixture: %v", err)
		}
	}

	_, err := pool.Exec(ctx, migrationSQL(t, "000002_rewrite_rule_invariants.up.sql"))

	if err == nil {
		t.Fatal("conflicting migration succeeded")
	}
	message := err.Error()
	want := routeID + "/" + ids[1] + "," + routeID + "/" + ids[0]
	if !strings.Contains(message, want) {
		t.Fatalf("migration error = %q, want sorted IDs %q", message, want)
	}
	for _, forbidden := range []string{"duplicate", "priority", "name"} {
		if strings.Contains(message, forbidden) {
			t.Fatalf("migration error leaks non-ID detail %q: %s", forbidden, message)
		}
	}
}

func insertTestRoute(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	id, err := newUUID()
	if err != nil {
		t.Fatalf("new route ID: %v", err)
	}
	_, err = pool.Exec(context.Background(), `INSERT INTO mcp_routes (id, slug, display_name, upstream_url, upstream_auth_mode) VALUES ($1, $2, 'Test', 'https://example.test/mcp', 'none')`, id, "test-"+id[:8])
	if err != nil {
		t.Fatalf("insert route: %v", err)
	}
	return id
}
