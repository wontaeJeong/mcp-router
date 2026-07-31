package routing

import (
	"errors"
	"net/http"
	"strings"

	"mcp-router/apps/router/internal/authn"
	"mcp-router/apps/router/internal/identity"
)

type handler struct {
	resolver  Resolver
	forwarder Forwarder
}

func NewHandler(resolver Resolver, forwarder Forwarder) http.Handler {
	return handler{resolver: resolver, forwarder: forwarder}
}

func (handler handler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	slug, ok := mcpNameFromPath(request.URL.Path)
	if !ok {
		http.NotFound(response, request)
		return
	}
	route, err := handler.resolver.ResolveBySlug(request.Context(), slug)
	if errors.Is(err, ErrRouteNotFound) {
		http.NotFound(response, request)
		return
	}
	if err != nil {
		http.Error(response, "route unavailable", http.StatusBadGateway)
		return
	}
	if !route.Enabled {
		http.Error(response, "route disabled", http.StatusServiceUnavailable)
		return
	}
	principal, _ := identity.FromContext(request.Context())
	if principal == nil {
		http.Error(response, "unauthorized", http.StatusUnauthorized)
		return
	}
	handler.forwarder.Forward(request.Context(), response, ForwardRequest{
		HTTPRequest: request, Identity: *principal, Route: route, RequestID: authn.RequestID(request.Context()),
	})
}

func mcpNameFromPath(path string) (string, bool) {
	const suffix = "/mcp"
	if !strings.HasPrefix(path, "/") || !strings.HasSuffix(path, suffix) {
		return "", false
	}
	name := strings.TrimSuffix(strings.TrimPrefix(path, "/"), suffix)
	if !validMCPName(name) {
		return "", false
	}
	return name, true
}

func validMCPName(name string) bool {
	if len(name) == 0 || len(name) > 63 || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for index := 1; index < len(name); index++ {
		character := name[index]
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' {
			return false
		}
	}
	switch name {
	case "admin", "api", "healthz", "readyz", "metrics", "debug", "static", "assets", "v1", ".well-known":
		return false
	default:
		return true
	}
}
