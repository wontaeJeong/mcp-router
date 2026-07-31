package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/session"
)

func TestAdminShellHandler_enforces_session_matrix(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		authorizeErr error
		wantStatus   int
		wantLocation string
		wantNoStore  bool
		wantShell    bool
	}{
		{name: "missing session", path: "/admin/", authorizeErr: session.ErrUnauthenticated, wantStatus: http.StatusFound, wantLocation: "/admin/login", wantNoStore: true},
		{name: "expired session on root", path: "/admin", authorizeErr: session.ErrUnauthenticated, wantStatus: http.StatusFound, wantLocation: "/admin/login", wantNoStore: true},
		{name: "expired session on deep link", path: "/admin/mcps/mock", authorizeErr: session.ErrUnauthenticated, wantStatus: http.StatusFound, wantLocation: "/admin/login", wantNoStore: true},
		{name: "forged non-admin record", path: "/admin/", authorizeErr: admin.ErrNotAdmin, wantStatus: http.StatusForbidden, wantNoStore: true},
		{name: "valid admin", path: "/admin/", wantStatus: http.StatusOK, wantShell: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			authorizer := &recordingShellAuthorizer{err: test.authorizeErr}
			shellCalls := 0
			shell := newAdminShellHandler(authorizer, http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				shellCalls++
				writer.Header().Set("Content-Type", "text/html")
				writer.WriteHeader(http.StatusOK)
			}))
			response := httptest.NewRecorder()

			shell.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if response.Header().Get("Location") != test.wantLocation {
				t.Fatalf("location = %q, want %q", response.Header().Get("Location"), test.wantLocation)
			}
			if got := response.Header().Get("Cache-Control"); (got == "no-store") != test.wantNoStore {
				t.Fatalf("Cache-Control = %q, want no-store=%t", got, test.wantNoStore)
			}
			if shellCalls != boolCount(test.wantShell) {
				t.Fatalf("shell calls = %d, want shell=%t", shellCalls, test.wantShell)
			}
			if authorizer.calls != 1 {
				t.Fatalf("authorization calls = %d, want 1", authorizer.calls)
			}
		})
	}
}

func TestMountAdmin_keeps_public_and_API_routes_outside_shell_gate(t *testing.T) {
	authorizer := &recordingShellAuthorizer{err: session.ErrUnauthenticated}
	shell := newAdminShellHandler(authorizer, http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	}))
	api := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/admin/login" || request.URL.Path == "/admin/oidc/callback" {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		writer.Header().Set("Content-Type", "application/problem+json")
		writer.WriteHeader(http.StatusUnauthorized)
	})
	assets := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Cache-Control", immutableAssetCacheControl)
		writer.WriteHeader(http.StatusOK)
	})
	router := newAdminTestRouter(adminHandlers{login: api, callback: api, api: api, assets: assets, shell: shell})

	for _, test := range []struct {
		name        string
		path        string
		wantStatus  int
		contentType string
		cache       string
	}{
		{name: "login", path: "/admin/login", wantStatus: http.StatusNoContent},
		{name: "callback", path: "/admin/oidc/callback", wantStatus: http.StatusNoContent},
		{name: "asset", path: "/admin/assets/app.js", wantStatus: http.StatusOK, cache: immutableAssetCacheControl},
		{name: "API", path: "/api/v1/me", wantStatus: http.StatusUnauthorized, contentType: "application/problem+json"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))

			if response.Code != test.wantStatus || response.Header().Get("Content-Type") != test.contentType || response.Header().Get("Cache-Control") != test.cache {
				t.Fatalf("response = status %d, content-type %q, cache %q", response.Code, response.Header().Get("Content-Type"), response.Header().Get("Cache-Control"))
			}
			if response.Header().Get("Location") != "" {
				t.Fatalf("public/API route redirected to %q", response.Header().Get("Location"))
			}
		})
	}
	if authorizer.calls != 0 {
		t.Fatalf("public/API routes invoked shell authorization %d times", authorizer.calls)
	}
}

func TestAdminShellHandler_fails_closed_without_serving_shell(t *testing.T) {
	authorizer := &recordingShellAuthorizer{err: errors.New("session repository unavailable")}
	shellCalled := false
	handler := newAdminShellHandler(authorizer, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { shellCalled = true }))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/", nil))

	if response.Code != http.StatusInternalServerError || shellCalled {
		t.Fatalf("response status = %d, shell called = %t", response.Code, shellCalled)
	}
}

type recordingShellAuthorizer struct {
	calls int
	err   error
}

func (authorizer *recordingShellAuthorizer) Authorize(context.Context, *http.Request) (session.Authentication, error) {
	authorizer.calls++
	return session.Authentication{}, authorizer.err
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}

func newAdminTestRouter(handlers adminHandlers) http.Handler {
	router := chi.NewRouter()
	mountAdmin(router, handlers)
	return router
}
