package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/routing"
)

func TestRouteStore_CRUD_conflicts_encryption_and_pagination(t *testing.T) {
	pool := integrationPool(t)
	cipher, err := NewSecretCipher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}
	store, err := NewRouteStore(pool, cipher)
	if err != nil {
		t.Fatalf("new route store: %v", err)
	}
	ctx := context.Background()
	write := admin.RouteWrite{Slug: "weather", DisplayName: "Weather", UpstreamURL: "https://example.test/mcp",
		UpstreamAuthMode: routing.UpstreamAuthStaticBearer, UpstreamSecret: json.RawMessage(`"route-token"`),
		Enabled: true, RequestTimeout: time.Second}

	created, err := store.Create(ctx, write)
	if err != nil {
		t.Fatalf("create route: %v", err)
	}
	if !created.SecretConfigured || created.Version != 1 {
		t.Fatalf("created route = %#v", created)
	}
	resolved, err := store.ResolveBySlug(ctx, created.Slug)
	if err != nil {
		t.Fatalf("resolve route: %v", err)
	}
	plaintext, err := cipher.Decrypt(resolved.EncryptedSecret)
	if err != nil || string(plaintext) != `"route-token"` {
		t.Fatalf("decrypted secret = %q, err=%v", plaintext, err)
	}

	write.ID, write.Version, write.UpstreamSecret = created.ID, created.Version, nil
	write.DisplayName = "Weather API"
	updated, err := store.Update(ctx, write)
	if err != nil {
		t.Fatalf("update without replacing secret: %v", err)
	}
	resolvedAfter, err := store.ResolveBySlug(ctx, created.Slug)
	if err != nil {
		t.Fatalf("resolve updated route: %v", err)
	}
	if string(resolvedAfter.EncryptedSecret) != string(resolved.EncryptedSecret) {
		t.Fatal("update without a secret changed encrypted secret")
	}
	if _, err := store.Update(ctx, write); !errors.Is(err, admin.ErrConflict) {
		t.Fatalf("stale update error = %v, want conflict", err)
	}
	toNone := write
	toNone.Version = updated.Version
	toNone.UpstreamAuthMode = routing.UpstreamAuthNone
	toNone.RemoveUpstreamSecret = true
	cleared, err := store.Update(ctx, toNone)
	if err != nil {
		t.Fatalf("clear secret on none transition: %v", err)
	}
	resolvedNone, err := store.ResolveBySlug(ctx, created.Slug)
	if err != nil || len(resolvedNone.EncryptedSecret) != 0 {
		t.Fatalf("none route retained encrypted secret: %#v, err=%v", resolvedNone, err)
	}
	incompatible := toNone
	incompatible.Version = cleared.Version
	incompatible.UpstreamAuthMode = routing.UpstreamAuthStaticHeaders
	incompatible.RemoveUpstreamSecret = false
	if _, err := store.Update(ctx, incompatible); !errors.Is(err, admin.ErrConflict) {
		t.Fatalf("auth mode change without replacement error = %v, want conflict", err)
	}
	if _, err := store.Create(ctx, admin.RouteWrite{Slug: created.Slug, DisplayName: "Duplicate", UpstreamURL: "https://duplicate.test",
		UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true, RequestTimeout: time.Second}); !errors.Is(err, admin.ErrConflict) {
		t.Fatalf("duplicate slug error = %v, want conflict", err)
	}

	for _, slug := range []string{"alpha", "zulu"} {
		if _, err := store.Create(ctx, admin.RouteWrite{Slug: slug, DisplayName: slug, UpstreamURL: "https://example.test/" + slug,
			UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true, RequestTimeout: time.Second}); err != nil {
			t.Fatalf("create pagination route %q: %v", slug, err)
		}
	}
	first, err := store.List(ctx, admin.RouteListQuery{Limit: 2})
	if err != nil {
		t.Fatalf("list first page: %v", err)
	}
	if len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %#v", first)
	}
	second, err := store.List(ctx, admin.RouteListQuery{AfterID: first.NextCursor, Limit: 2})
	if err != nil || len(second.Items) != 1 || second.Items[0].ID == first.Items[0].ID || second.Items[0].ID == first.Items[1].ID {
		t.Fatalf("second page = %#v, err=%v", second, err)
	}

	if err := store.Delete(ctx, created.ID, cleared.Version); err != nil {
		t.Fatalf("soft disable route: %v", err)
	}
	disabled, err := store.ResolveBySlug(ctx, created.Slug)
	if err != nil || disabled.Enabled {
		t.Fatalf("disabled route = %#v, err=%v", disabled, err)
	}
}
