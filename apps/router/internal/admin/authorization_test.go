package admin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mcp-router/apps/router/internal/session"
)

type authorizationClock struct{ now time.Time }

func (clock *authorizationClock) Now() time.Time { return clock.now }

func TestSessionAuthorizer_Authorize_returns_typed_outcomes(t *testing.T) {
	// Given
	now := time.Date(2026, time.July, 13, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		identity    session.Identity
		prepare     func(*sessionRepo, *authorizationClock)
		cookieValue string
		wantErr     error
	}{
		{name: "missing session", wantErr: session.ErrUnauthenticated},
		{name: "invalid random cookie", cookieValue: "random-invalid-cookie", wantErr: session.ErrUnauthenticated},
		{name: "expired session", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, prepare: func(_ *sessionRepo, clock *authorizationClock) { clock.now = now.Add(11 * time.Minute) }, wantErr: session.ErrUnauthenticated},
		{name: "non-admin session", identity: session.Identity{Subject: "user", LoginID: "bob", Groups: []string{"users"}}, wantErr: ErrNotAdmin},
		{name: "valid admin session", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}},
		{name: "forged persisted identity and groups", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, prepare: func(repository *sessionRepo, _ *authorizationClock) {
			for key, value := range repository.values {
				value.Subject = "forged"
				value.LoginID = "mallory"
				value.Groups = []string{"users"}
				repository.values[key] = value
			}
		}, wantErr: ErrNotAdmin},
		{name: "stale persisted groups after login", identity: session.Identity{Subject: "admin", LoginID: "alice", Groups: []string{"admins"}}, prepare: func(repository *sessionRepo, _ *authorizationClock) {
			for key, value := range repository.values {
				value.Groups = []string{"users"}
				repository.values[key] = value
			}
		}, wantErr: ErrNotAdmin},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clock := &authorizationClock{now: now}
			repository := &sessionRepo{values: map[string]session.Session{}}
			manager, err := session.NewManager(repository, session.Config{IdleTimeout: 10 * time.Minute, AbsoluteTTL: time.Hour, TouchInterval: 5 * time.Minute, Clock: clock, Cookie: session.CookieConfig{Mode: session.CookieModeLocalHTTP, Name: "admin"}})
			if err != nil {
				t.Fatalf("new session manager: %v", err)
			}
			authorizer, err := NewSessionAuthorizer(manager, []string{"admins"})
			if err != nil {
				t.Fatalf("new session authorizer: %v", err)
			}
			request := httptest.NewRequest(http.MethodGet, "http://router.test/api/v1/me", nil)
			if test.identity.Subject != "" {
				login, loginErr := manager.Login(context.Background(), test.identity)
				if loginErr != nil {
					t.Fatalf("login: %v", loginErr)
				}
				request.AddCookie(login.Cookie)
			} else if test.cookieValue != "" {
				request.AddCookie(&http.Cookie{Name: "admin", Value: test.cookieValue})
			}
			if test.prepare != nil {
				test.prepare(repository, clock)
			}

			// When
			authentication, err := authorizer.Authorize(request.Context(), request)

			// Then
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("authorize error = %v, want %v", err, test.wantErr)
				}
				if authentication.Subject != "" || authentication.CSRFToken != "" {
					t.Fatalf("failed authorization exposed authentication: %#v", authentication)
				}
				return
			}
			if err != nil {
				t.Fatalf("authorize: %v", err)
			}
			if authentication.Subject != "admin" || authentication.LoginID != "alice" {
				t.Fatalf("authentication = %#v", authentication)
			}
		})
	}
}

func TestSessionAuthorizer_Middleware_preserves_problem_responses(t *testing.T) {
	// Given
	clock := &authorizationClock{now: time.Date(2026, time.July, 13, 12, 0, 0, 0, time.UTC)}
	manager, err := session.NewManager(&sessionRepo{values: map[string]session.Session{}}, session.Config{IdleTimeout: time.Minute, AbsoluteTTL: time.Hour, TouchInterval: time.Minute, Clock: clock, Cookie: session.CookieConfig{Mode: session.CookieModeLocalHTTP, Name: "admin"}})
	if err != nil {
		t.Fatalf("new session manager: %v", err)
	}
	authorizer, err := NewSessionAuthorizer(manager, []string{"admins"})
	if err != nil {
		t.Fatalf("new session authorizer: %v", err)
	}
	next := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusNoContent) })
	request := httptest.NewRequest(http.MethodGet, "http://router.test/api/v1/me", nil)
	request.Header.Set("X-Request-ID", "request-5b")
	response := httptest.NewRecorder()

	// When
	authorizer.Middleware(next).ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusUnauthorized || response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("response = %d %q: %s", response.Code, response.Header().Get("Content-Type"), response.Body.String())
	}
	if response.Body.String() != "{\"type\":\"about:blank\",\"title\":\"unauthenticated\",\"status\":401,\"requestId\":\"request-5b\"}\n" {
		t.Fatalf("problem response = %s", response.Body.String())
	}
}
