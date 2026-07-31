package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/session"
)

func TestAdminShell_live_HTTP_session_matrix(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		identity     session.Identity
		cookieValue  string
		prepare      func(*shellSessionRepository)
		expired      bool
		wantStatus   int
		wantLocation string
		wantType     string
		wantCache    string
		wantLookups  int
		wantShell    bool
		wantErr      error
	}{
		{name: "public login", path: "/admin/login", wantStatus: http.StatusNoContent},
		{name: "public callback", path: "/admin/oidc/callback", wantStatus: http.StatusNoContent},
		{name: "public asset", path: "/admin/assets/app.js", wantStatus: http.StatusOK, wantCache: immutableAssetCacheControl},
		{name: "missing root", path: "/admin", wantStatus: http.StatusFound, wantLocation: "/admin/login", wantType: "text/html; charset=utf-8", wantCache: "no-store", wantErr: session.ErrUnauthenticated},
		{name: "missing slash root", path: "/admin/", wantStatus: http.StatusFound, wantLocation: "/admin/login", wantType: "text/html; charset=utf-8", wantCache: "no-store", wantErr: session.ErrUnauthenticated},
		{name: "expired deep link", path: "/admin/mcps/mock", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, expired: true, wantStatus: http.StatusFound, wantLocation: "/admin/login", wantType: "text/html; charset=utf-8", wantCache: "no-store", wantLookups: 1, wantErr: session.ErrUnauthenticated},
		{name: "valid admin", path: "/admin/", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, wantStatus: http.StatusOK, wantType: "text/html", wantLookups: 1, wantShell: true},
		{name: "invalid random cookie", path: "/admin/", cookieValue: "random-invalid-cookie", wantStatus: http.StatusFound, wantLocation: "/admin/login", wantType: "text/html; charset=utf-8", wantCache: "no-store", wantLookups: 1, wantErr: session.ErrUnauthenticated},
		{name: "legitimate non-admin session", path: "/admin/", identity: session.Identity{Subject: "user", LoginID: "bob", Groups: []string{"users"}}, wantStatus: http.StatusForbidden, wantType: "text/plain; charset=utf-8", wantCache: "no-store", wantLookups: 1, wantErr: admin.ErrNotAdmin},
		{name: "forged persisted identity and groups", path: "/admin/", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, prepare: func(repository *shellSessionRepository) {
			for key, value := range repository.values {
				value.Subject = "forged"
				value.LoginID = "mallory"
				value.Groups = []string{"users"}
				repository.values[key] = value
			}
		}, wantStatus: http.StatusForbidden, wantType: "text/plain; charset=utf-8", wantCache: "no-store", wantLookups: 1, wantErr: admin.ErrNotAdmin},
		{name: "stale persisted groups", path: "/admin/mcps/mock", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, prepare: func(repository *shellSessionRepository) {
			for key, value := range repository.values {
				value.Groups = []string{"users"}
				repository.values[key] = value
			}
		}, wantStatus: http.StatusForbidden, wantType: "text/plain; charset=utf-8", wantCache: "no-store", wantLookups: 1, wantErr: admin.ErrNotAdmin},
		{name: "missing API session", path: "/api/v1/me", wantStatus: http.StatusUnauthorized, wantType: "application/problem+json"},
		{name: "non-admin API session", path: "/api/v1/me", identity: session.Identity{Subject: "user", LoginID: "bob", Groups: []string{"users"}}, wantStatus: http.StatusForbidden, wantType: "application/problem+json", wantLookups: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clock := &shellTestClock{now: time.Date(2026, time.July, 14, 12, 0, 0, 0, time.UTC)}
			repository := &shellSessionRepository{values: map[string]session.Session{}}
			manager, err := session.NewManager(repository, session.Config{
				IdleTimeout: time.Minute, AbsoluteTTL: time.Hour, TouchInterval: time.Minute,
				Clock: clock, Cookie: session.CookieConfig{Mode: session.CookieModeLocalHTTP, Name: "admin-test"},
			})
			if err != nil {
				t.Fatalf("new session manager: %v", err)
			}
			authorizer, err := admin.NewSessionAuthorizer(manager, []string{"admins"})
			if err != nil {
				t.Fatalf("new session authorizer: %v", err)
			}
			router := chi.NewRouter()
			public := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusNoContent) })
			assets := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Cache-Control", immutableAssetCacheControl)
				writer.WriteHeader(http.StatusOK)
			})
			recordingAuthorizer := &liveShellAuthorizer{delegate: authorizer}
			shellCalls := 0
			shell := newAdminShellHandler(recordingAuthorizer, http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				shellCalls++
				writer.Header().Set("Content-Type", "text/html")
				writer.WriteHeader(http.StatusOK)
			}))
			api := authorizer.Middleware(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusNoContent) }))
			mountAdmin(router, adminHandlers{login: public, callback: public, api: api, assets: assets, shell: shell})
			server := httptest.NewServer(router)
			defer server.Close()

			request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+test.path, nil)
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			if test.identity.Subject != "" {
				login, loginErr := manager.Login(request.Context(), test.identity)
				if loginErr != nil {
					t.Fatalf("login: %v", loginErr)
				}
				request.AddCookie(login.Cookie)
				if test.expired {
					clock.now = clock.now.Add(2 * time.Minute)
				}
			} else if test.cookieValue != "" {
				request.AddCookie(&http.Cookie{Name: "admin-test", Value: test.cookieValue})
			}
			if test.prepare != nil {
				test.prepare(repository)
			}
			client := server.Client()
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

			response, err := client.Do(request)
			if err != nil {
				t.Fatalf("HTTP request: %v", err)
			}
			defer response.Body.Close()

			if response.StatusCode != test.wantStatus || response.Header.Get("Location") != test.wantLocation {
				t.Fatalf("response = status %d, location %q", response.StatusCode, response.Header.Get("Location"))
			}
			if response.Header.Get("Content-Type") != test.wantType || response.Header.Get("Cache-Control") != test.wantCache {
				t.Fatalf("headers = content-type %q, cache %q", response.Header.Get("Content-Type"), response.Header.Get("Cache-Control"))
			}
			if repository.lookups != test.wantLookups {
				t.Fatalf("session lookups = %d, want %d", repository.lookups, test.wantLookups)
			}
			if shellCalls != boolCount(test.wantShell) {
				t.Fatalf("shell calls = %d, want shell=%t", shellCalls, test.wantShell)
			}
			if !errors.Is(recordingAuthorizer.err, test.wantErr) {
				t.Fatalf("shell authorization error = %v, want %v", recordingAuthorizer.err, test.wantErr)
			}
		})
	}
}

type shellTestClock struct{ now time.Time }

func (clock *shellTestClock) Now() time.Time { return clock.now }

type liveShellAuthorizer struct {
	delegate *admin.SessionAuthorizer
	err      error
}

func (authorizer *liveShellAuthorizer) Authorize(ctx context.Context, request *http.Request) (session.Authentication, error) {
	authentication, err := authorizer.delegate.Authorize(ctx, request)
	authorizer.err = err
	return authentication, err
}

type shellSessionRepository struct {
	values  map[string]session.Session
	lookups int
}

func (repository *shellSessionRepository) Create(_ context.Context, value session.Session) error {
	repository.values[string(value.IDHash)] = value
	return nil
}

func (repository *shellSessionRepository) Rotate(_ context.Context, previousIDHash []byte, next session.Session) error {
	delete(repository.values, string(previousIDHash))
	repository.values[string(next.IDHash)] = next
	return nil
}

func (repository *shellSessionRepository) FindByIDHash(_ context.Context, idHash []byte) (session.Session, error) {
	value, ok := repository.values[string(idHash)]
	if !ok {
		return session.Session{}, session.ErrNotFound
	}
	return value, nil
}

func (repository *shellSessionRepository) FindActiveByIDHash(_ context.Context, idHash []byte, now time.Time) (session.Session, error) {
	repository.lookups++
	value, ok := repository.values[string(idHash)]
	if !ok || !value.ExpiresAt.After(now) || !value.AbsoluteExpiresAt.After(now) {
		return session.Session{}, session.ErrNotFound
	}
	return value, nil
}

func (repository *shellSessionRepository) Touch(_ context.Context, touch session.Touch) error {
	value, ok := repository.values[string(touch.IDHash)]
	if !ok {
		return session.ErrNotFound
	}
	value.ExpiresAt = touch.ExpiresAt
	value.LastSeenAt = touch.SeenAt
	repository.values[string(touch.IDHash)] = value
	return nil
}

func (repository *shellSessionRepository) DeleteByIDHash(_ context.Context, idHash []byte) error {
	if _, ok := repository.values[string(idHash)]; !ok {
		return session.ErrNotFound
	}
	delete(repository.values, string(idHash))
	return nil
}

func (repository *shellSessionRepository) DeleteExpired(_ context.Context, now time.Time) (int64, error) {
	var deleted int64
	for key, value := range repository.values {
		if !value.ExpiresAt.After(now) || !value.AbsoluteExpiresAt.After(now) {
			delete(repository.values, key)
			deleted++
		}
	}
	return deleted, nil
}

var _ session.Repository = (*shellSessionRepository)(nil)
