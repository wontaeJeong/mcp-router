package routing

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mcp-router/apps/router/internal/identity"
)

func TestHandler_returnsNotFound_when_routeIsMissing(t *testing.T) {
	// Given
	handler := NewHandler(resolverFunc(func(context.Context, string) (Route, error) {
		return Route{}, ErrRouteNotFound
	}), forwarderFunc(func(context.Context, http.ResponseWriter, ForwardRequest) {
		t.Fatal("forwarder must not run")
	}))
	response := httptest.NewRecorder()

	// When
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/missing/mcp", nil))

	// Then
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestHandler_returnsServiceUnavailable_when_routeIsDisabled(t *testing.T) {
	// Given
	handler := NewHandler(resolverFunc(func(context.Context, string) (Route, error) {
		return Route{Slug: "disabled", Enabled: false}, nil
	}), forwarderFunc(func(context.Context, http.ResponseWriter, ForwardRequest) {
		t.Fatal("forwarder must not run")
	}))
	response := httptest.NewRecorder()

	// When
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/disabled/mcp", nil))

	// Then
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestHandler_forwardsResolvedRoute_forSupportedMethods(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			// Given
			resolved := Route{ID: "route-1", Slug: "example", Enabled: true, RequestTimeout: time.Second}
			var forwarded ForwardRequest
			handler := NewHandler(resolverFunc(func(_ context.Context, slug string) (Route, error) {
				if slug != "example" {
					t.Fatalf("slug = %q, want example", slug)
				}
				return resolved, nil
			}), forwarderFunc(func(_ context.Context, response http.ResponseWriter, request ForwardRequest) {
				forwarded = request
				response.WriteHeader(http.StatusNoContent)
			}))
			response := httptest.NewRecorder()
			request := httptest.NewRequest(method, "/example/mcp?cursor=next", nil)
			request = request.WithContext(identity.WithContext(request.Context(), &identity.Identity{Subject: "subject"}))

			// When
			handler.ServeHTTP(response, request)

			// Then
			if response.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
			}
			if forwarded.HTTPRequest == nil {
				t.Fatal("request was not forwarded")
			}
			if forwarded.Route.ID != resolved.ID || forwarded.Route.Slug != resolved.Slug || forwarded.HTTPRequest.Method != method || forwarded.HTTPRequest.URL.Path != "/example/mcp" || forwarded.HTTPRequest.URL.RawQuery != "cursor=next" {
				t.Fatalf("forwarded request did not preserve route, method, path, and query")
			}
		})
	}
}

func TestHandler_returnsBadGateway_when_resolverFails(t *testing.T) {
	// Given
	handler := NewHandler(resolverFunc(func(context.Context, string) (Route, error) {
		return Route{}, errors.New("store unavailable")
	}), forwarderFunc(func(context.Context, http.ResponseWriter, ForwardRequest) {
		t.Fatal("forwarder must not run")
	}))
	response := httptest.NewRecorder()

	// When
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/example/mcp", nil))

	// Then
	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
}

func TestHandler_returnsNotFound_withoutResolving_when_pathIsInvalid(t *testing.T) {
	for _, path := range []string{"/mcp/mock", "/admin/mcp", "/Bad/mcp", "/a_b/mcp", "/mock/mcp/extra"} {
		t.Run(path, func(t *testing.T) {
			// Given
			handler := NewHandler(resolverFunc(func(context.Context, string) (Route, error) {
				t.Fatal("resolver must not run")
				return Route{}, nil
			}), forwarderFunc(func(context.Context, http.ResponseWriter, ForwardRequest) {
				t.Fatal("forwarder must not run")
			}))
			response := httptest.NewRecorder()

			// When
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

			// Then
			if response.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
			}
		})
	}
}

type resolverFunc func(context.Context, string) (Route, error)

func (fn resolverFunc) ResolveBySlug(ctx context.Context, slug string) (Route, error) {
	return fn(ctx, slug)
}

type forwarderFunc func(context.Context, http.ResponseWriter, ForwardRequest)

func (fn forwarderFunc) Forward(ctx context.Context, response http.ResponseWriter, request ForwardRequest) {
	fn(ctx, response, request)
}
