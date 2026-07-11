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
	slug, ok := slugFromPath(request.URL.Path)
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

func slugFromPath(path string) (string, bool) {
	const prefix = "/mcp/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	slug := strings.TrimPrefix(path, prefix)
	return slug, slug != "" && !strings.Contains(slug, "/")
}
