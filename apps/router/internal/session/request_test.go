package session

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestManager_Login_sets_the_production_host_cookie(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	manager := newTestManager(t, newTestRepository(), clock)

	result, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})

	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if result.Cookie.Name != ProductionCookieName {
		t.Fatalf("cookie name = %q, want %q", result.Cookie.Name, ProductionCookieName)
	}
	if !result.Cookie.Secure || !result.Cookie.HttpOnly || result.Cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("production cookie lacks required security attributes")
	}
	if result.Cookie.Path != "/" || result.Cookie.Domain != "" {
		t.Fatal("production cookie is not host-only at root path")
	}
}

func TestNewManager_allows_only_distinct_insecure_local_HTTP_cookie(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()

	manager, err := NewManager(repository, Config{
		IdleTimeout:   10 * time.Minute,
		AbsoluteTTL:   time.Hour,
		TouchInterval: time.Minute,
		Clock:         clock,
		Random:        &testRandom{},
		Cookie: CookieConfig{
			Mode: CookieModeLocalHTTP,
			Name: "mcp-router-admin-local",
		},
	})
	_, invalidErr := NewManager(repository, Config{
		IdleTimeout:   time.Minute,
		AbsoluteTTL:   time.Hour,
		TouchInterval: time.Minute,
		Cookie: CookieConfig{
			Mode: CookieModeLocalHTTP,
			Name: ProductionCookieName,
		},
	})

	if err != nil {
		t.Fatalf("new local manager: %v", err)
	}
	result, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("local login: %v", err)
	}
	if result.Cookie.Secure || result.Cookie.Name != "mcp-router-admin-local" {
		t.Fatal("local HTTP cookie was not explicitly insecure and distinct")
	}
	if !errors.Is(invalidErr, ErrInvalidConfig) {
		t.Fatalf("invalid local config error = %v, want invalid config", invalidErr)
	}
}

func TestManager_AuthorizeStateChange_accepts_matching_CSRF_and_origin(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	manager := newTestManager(t, newTestRepository(), clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	request := httptest.NewRequest("POST", "https://admin.example.test/api/admin/routes", nil)
	request.AddCookie(login.Cookie)
	request.Header.Set("Origin", "https://admin.example.test")
	request.Header.Set(CSRFHeaderName, login.CSRFToken)

	identity, err := manager.AuthorizeStateChange(context.Background(), request)

	if err != nil {
		t.Fatalf("authorize state change: %v", err)
	}
	if identity.Subject != "subject" {
		t.Fatalf("subject = %q, want subject", identity.Subject)
	}
}

func TestManager_AuthorizeStateChange_rejects_missing_CSRF_and_cross_origin_requests(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	manager := newTestManager(t, newTestRepository(), clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	missingToken := httptest.NewRequest("POST", "https://admin.example.test/api/admin/routes", nil)
	missingToken.AddCookie(login.Cookie)
	missingToken.Header.Set("Origin", "https://admin.example.test")
	crossOrigin := httptest.NewRequest("POST", "https://admin.example.test/api/admin/routes", nil)
	crossOrigin.AddCookie(login.Cookie)
	crossOrigin.Header.Set("Origin", "https://attacker.example")
	crossOrigin.Header.Set(CSRFHeaderName, login.CSRFToken)

	_, missingTokenErr := manager.AuthorizeStateChange(context.Background(), missingToken)
	_, crossOriginErr := manager.AuthorizeStateChange(context.Background(), crossOrigin)

	if !errors.Is(missingTokenErr, ErrCSRF) {
		t.Fatalf("missing CSRF error = %v, want CSRF", missingTokenErr)
	}
	if !errors.Is(crossOriginErr, ErrOrigin) {
		t.Fatalf("cross-origin error = %v, want origin", crossOriginErr)
	}
}

func TestManager_AuthorizeStateChange_accepts_matching_referer(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	manager := newTestManager(t, newTestRepository(), clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	request := httptest.NewRequest("POST", "https://admin.example.test/api/admin/routes", nil)
	request.AddCookie(login.Cookie)
	request.Header.Set("Referer", "https://admin.example.test/routes/1")
	request.Header.Set(CSRFHeaderName, login.CSRFToken)

	_, err = manager.AuthorizeStateChange(context.Background(), request)

	if err != nil {
		t.Fatalf("authorize state change with referer: %v", err)
	}
}
