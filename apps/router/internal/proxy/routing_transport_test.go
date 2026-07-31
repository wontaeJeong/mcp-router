package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/routing"
)

func TestForwarder_preservesMCPTransportThroughRoutingRequest_forSupportedMethods(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			// Given
			received := make(chan *http.Request, 1)
			upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				received <- request.Clone(request.Context())
				response.Header().Set("Mcp-Session-Id", "upstream-session")
				response.WriteHeader(http.StatusAccepted)
			}))
			defer upstream.Close()
			route := routing.Route{ID: "route-1", Slug: "example", UpstreamURL: upstream.URL + "/mcp?fixed=1", UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true}
			handler := newRoutingTestHandler(route, newTestForwarder(t, nil))
			request := httptest.NewRequest(method, "/example/mcp?cursor=next", nil)
			request.Header.Set("Mcp-Session-Id", "client-session")
			request.Header.Set("MCP-Protocol-Version", "2025-03-26")
			request.Header.Set("Last-Event-ID", "event-7")
			response := httptest.NewRecorder()

			// When
			handler.ServeHTTP(response, request)

			// Then
			if response.Code != http.StatusAccepted || response.Header().Get("Mcp-Session-Id") != "upstream-session" {
				t.Fatalf("response status=%d session=%q", response.Code, response.Header().Get("Mcp-Session-Id"))
			}
			forwarded := <-received
			if forwarded.Method != method || forwarded.URL.Path != "/mcp" || forwarded.URL.RawQuery != "fixed=1&cursor=next" {
				t.Fatalf("upstream request = %s %s?%s", forwarded.Method, forwarded.URL.Path, forwarded.URL.RawQuery)
			}
			if forwarded.Header.Get("Mcp-Session-Id") != "client-session" || forwarded.Header.Get("MCP-Protocol-Version") != "2025-03-26" || forwarded.Header.Get("Last-Event-ID") != "event-7" {
				t.Fatalf("upstream MCP headers = %v", forwarded.Header)
			}
		})
	}
}

func TestForwarder_doesNotMutateRoutingRequestHeaders_whenScrubbingCredentials(t *testing.T) {
	// Given
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	route := routing.Route{ID: "route-1", Slug: "example", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true}
	handler := newRoutingTestHandler(route, newTestForwarder(t, nil))
	request := httptest.NewRequest(http.MethodGet, "/example/mcp", nil)
	request.Header.Set("Authorization", "Bearer client-token")
	request.Header.Set("X-MCP-Router-Subject", "spoofed-subject")
	response := httptest.NewRecorder()

	// When
	handler.ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if request.Header.Get("Authorization") != "Bearer client-token" || request.Header.Get("X-MCP-Router-Subject") != "spoofed-subject" {
		t.Fatalf("routing request headers were mutated: %v", request.Header)
	}
}

func newRoutingTestHandler(route routing.Route, forwarder Forwarder) http.Handler {
	resolved := routing.NewHandler(routeResolver{route: route}, forwarder)
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		principal := identity.Identity{Subject: "subject-1", LoginID: "alice", Issuer: "issuer"}
		ctx := identity.WithContext(request.Context(), &principal)
		resolved.ServeHTTP(response, request.WithContext(ctx))
	})
}

type routeResolver struct {
	route routing.Route
}

func (resolver routeResolver) ResolveBySlug(context.Context, string) (routing.Route, error) {
	return resolver.route, nil
}
