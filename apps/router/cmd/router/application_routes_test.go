package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"mcp-router/apps/router/internal/authn"
	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/routing"
)

func TestApplicationRouter_routesOnlyCanonicalAdminAPI(t *testing.T) {
	// Given
	handler := newApplicationRouter(applicationHandlers{
		readiness: statusHandler(http.StatusOK, "ready"),
		mcp:       http.NotFoundHandler(),
		admin: adminHandlers{
			login: http.NotFoundHandler(), callback: http.NotFoundHandler(),
			api:    http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusUnauthorized) }),
			assets: http.NotFoundHandler(), shell: http.NotFoundHandler(),
		},
	})

	for _, test := range []struct {
		name   string
		path   string
		status int
	}{
		{name: "canonical api", path: "/api/v1/me", status: http.StatusUnauthorized},
		{name: "legacy api", path: "/api/admin/me", status: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			// When
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))

			// Then
			if response.Code != test.status {
				t.Fatalf("expected status %d, got %d", test.status, response.Code)
			}
		})
	}
}

func TestApplicationRouter_authenticatesOnlyCanonicalMCPPath(t *testing.T) {
	// Given
	validator := &recordingValidator{}
	resolver := &seededResolver{routes: map[string]routing.Route{
		"mock": {ID: "route-mock", Slug: "mock", Enabled: true},
	}}
	forwarder := &recordingForwarder{}
	mcp := authn.Middleware(validator)(routing.NewHandler(resolver, forwarder))
	handler := newApplicationRouter(applicationHandlers{
		readiness: statusHandler(http.StatusOK, "ready"),
		mcp:       mcp,
		admin:     notFoundAdminHandlers(),
	})

	for _, path := range []string{"/mcp/mock", "/mock/mcp/extra", "/nested/mock/mcp"} {
		// When
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, path, nil)
		request.Header.Set("Authorization", "Bearer local-token")
		handler.ServeHTTP(response, request)

		// Then
		if response.Code != http.StatusNotFound {
			t.Fatalf("path %q: expected status %d, got %d", path, http.StatusNotFound, response.Code)
		}
	}
	if validator.calls != 0 || resolver.calls != 0 || forwarder.calls != 0 {
		t.Fatalf("malformed or legacy paths entered MCP pipeline: validator=%d resolver=%d forwarder=%d", validator.calls, resolver.calls, forwarder.calls)
	}

	// When
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/mock/mcp", nil)
	request.Header.Set("Authorization", "Bearer local-token")
	handler.ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}
	if validator.calls != 1 || resolver.calls != 1 || resolver.lastSlug != "mock" || forwarder.calls != 1 || forwarder.routeID != "route-mock" {
		t.Fatalf("canonical path was not composed through auth, seeded route lookup, and forwarding: validator=%d resolver=%d slug=%q forwarder=%d route=%q", validator.calls, resolver.calls, resolver.lastSlug, forwarder.calls, forwarder.routeID)
	}
}

func TestApplicationRouter_rejectsCanonicalMCPBeforeRouteLookupWithoutToken(t *testing.T) {
	// Given
	validator := &recordingValidator{}
	resolver := &seededResolver{routes: map[string]routing.Route{
		"mock": {ID: "route-mock", Slug: "mock", Enabled: true},
	}}
	forwarder := &recordingForwarder{}
	handler := newApplicationRouter(applicationHandlers{
		readiness: statusHandler(http.StatusOK, "ready"),
		mcp:       authn.Middleware(validator)(routing.NewHandler(resolver, forwarder)),
		admin:     notFoundAdminHandlers(),
	})

	// When
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/mock/mcp", nil))

	// Then
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
	}
	if validator.calls != 0 || resolver.calls != 0 || forwarder.calls != 0 {
		t.Fatalf("missing token passed authentication boundary: validator=%d resolver=%d forwarder=%d", validator.calls, resolver.calls, forwarder.calls)
	}
}

func TestApplicationRouter_mounts_only_PRD_methods(t *testing.T) {
	recordingMCP := &statusRecordingHandler{status: http.StatusNoContent}
	handler := newApplicationRouter(applicationHandlers{
		readiness: statusHandler(http.StatusOK, "ready"),
		mcp:       recordingMCP,
		admin:     notFoundAdminHandlers(),
	})

	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, "/mock/mcp", nil))
		if response.Code != http.StatusNoContent {
			t.Fatalf("method %s status = %d, want %d", method, response.Code, http.StatusNoContent)
		}
	}
	for _, test := range []struct{ method, path string }{
		{method: http.MethodPut, path: "/mock/mcp"},
		{method: http.MethodPost, path: "/readyz"},
		{method: http.MethodPost, path: "/admin/"},
		{method: http.MethodPost, path: "/admin/assets/app.js"},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s status = %d, want %d", test.method, test.path, response.Code, http.StatusMethodNotAllowed)
		}
	}
	if recordingMCP.calls != 3 {
		t.Fatalf("MCP handler calls = %d, want 3", recordingMCP.calls)
	}
}

func notFoundAdminHandlers() adminHandlers {
	return adminHandlers{login: http.NotFoundHandler(), callback: http.NotFoundHandler(), api: http.NotFoundHandler(), assets: http.NotFoundHandler(), shell: http.NotFoundHandler()}
}

type statusRecordingHandler struct {
	status int
	calls  int
}

func (handler *statusRecordingHandler) ServeHTTP(writer http.ResponseWriter, _ *http.Request) {
	handler.calls++
	writer.WriteHeader(handler.status)
}

type recordingValidator struct{ calls int }

func (validator *recordingValidator) Validate(_ context.Context, token string) (*identity.Identity, error) {
	validator.calls++
	return &identity.Identity{Subject: "subject", LoginID: token, Issuer: "issuer"}, nil
}

type seededResolver struct {
	routes   map[string]routing.Route
	calls    int
	lastSlug string
}

func (resolver *seededResolver) ResolveBySlug(_ context.Context, slug string) (routing.Route, error) {
	resolver.calls++
	resolver.lastSlug = slug
	route, ok := resolver.routes[slug]
	if !ok {
		return routing.Route{}, routing.ErrRouteNotFound
	}
	return route, nil
}

type recordingForwarder struct {
	calls   int
	routeID string
}

func (forwarder *recordingForwarder) Forward(_ context.Context, response http.ResponseWriter, request routing.ForwardRequest) {
	forwarder.calls++
	forwarder.routeID = request.Route.ID
	response.WriteHeader(http.StatusNoContent)
}
