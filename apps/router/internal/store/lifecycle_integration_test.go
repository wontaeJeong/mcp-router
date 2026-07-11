package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/audit"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/session"
)

func TestRewriteSessionAndAuditStores_persist_lifecycle(t *testing.T) {
	pool := integrationPool(t)
	cipher, err := NewSecretCipher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}
	routes, err := NewRouteStore(pool, cipher)
	if err != nil {
		t.Fatalf("new route store: %v", err)
	}
	ctx := context.Background()
	route, err := routes.Create(ctx, admin.RouteWrite{Slug: "rules", DisplayName: "Rules", UpstreamURL: "https://example.test",
		UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true, RequestTimeout: time.Second})
	if err != nil {
		t.Fatalf("create route: %v", err)
	}

	rules := NewRewriteRuleStore(pool)
	second, err := rules.Create(ctx, admin.RewriteRuleWrite{RouteID: route.ID, Name: "second", Enabled: true, Priority: 20,
		Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationDelete, Path: "/params/private"}}})
	if err != nil {
		t.Fatalf("create second rule: %v", err)
	}
	first, err := rules.Create(ctx, admin.RewriteRuleWrite{RouteID: route.ID, Name: "first", Enabled: true, Priority: 10,
		Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/user", Value: json.RawMessage(`"${identity.sub}"`)}}})
	if err != nil {
		t.Fatalf("create first rule: %v", err)
	}
	listed, err := rules.ListEnabledByRouteID(ctx, route.ID)
	if err != nil || len(listed) != 2 || listed[0].ID != first.ID || listed[1].ID != second.ID {
		t.Fatalf("ordered rules = %#v, err=%v", listed, err)
	}
	update := admin.RewriteRuleWrite{ID: first.ID, RouteID: route.ID, Name: first.Name, Enabled: true, Priority: 5,
		Operations: first.Operations, Version: first.Version}
	updated, err := rules.Update(ctx, update)
	if err != nil {
		t.Fatalf("update rule: %v", err)
	}
	if _, err := rules.Update(ctx, update); !errors.Is(err, admin.ErrConflict) {
		t.Fatalf("stale rule update error = %v", err)
	}
	if err := rules.Delete(ctx, route.ID, first.ID, updated.Version); err != nil {
		t.Fatalf("delete rule: %v", err)
	}

	sessions := NewSessionStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	old := session.Session{IDHash: []byte("old-hash"), Subject: "subject", LoginID: "admin", Groups: []string{"admins"},
		CSRFSecret: []byte("csrf"), ExpiresAt: now.Add(time.Hour), AbsoluteExpiresAt: now.Add(2 * time.Hour), CreatedAt: now, LastSeenAt: now}
	if err := sessions.Create(ctx, old); err != nil {
		t.Fatalf("create session: %v", err)
	}
	next := old
	next.IDHash = []byte("next-hash")
	if err := sessions.Rotate(ctx, old.IDHash, next); err != nil {
		t.Fatalf("rotate session: %v", err)
	}
	if _, err := sessions.FindByIDHash(ctx, old.IDHash); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("old session error = %v", err)
	}
	if _, err := sessions.FindActiveByIDHash(ctx, next.IDHash, now); err != nil {
		t.Fatalf("find rotated session: %v", err)
	}

	audits := NewAuditStore(pool)
	event, err := audits.Append(ctx, audit.Event{ActorSubject: "subject", ActorLoginID: "admin", Action: "route.create",
		ResourceType: "route", ResourceID: route.ID, RequestID: "request", AfterData: json.RawMessage(`{"slug":"rules","upstreamSecret":"forbidden"}`)})
	if err != nil {
		t.Fatalf("append audit: %v", err)
	}
	var redacted map[string]json.RawMessage
	if err := json.Unmarshal(event.AfterData, &redacted); err != nil || len(redacted) != 1 || string(redacted["slug"]) != `"rules"` {
		t.Fatalf("redacted audit = %s, err=%v", event.AfterData, err)
	}
	page, err := audits.List(ctx, audit.ListQuery{Action: "route.create", Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != event.ID {
		t.Fatalf("audit page = %#v, err=%v", page, err)
	}
}
