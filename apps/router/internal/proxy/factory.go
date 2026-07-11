package proxy

import (
	"context"
	"net/http"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/routing"
)

type Request struct {
	HTTPRequest *http.Request
	Identity    identity.Identity
	Route       routing.Route
	RequestID   string
}

// Forwarder preserves the inbound HTTP/MCP transport semantics while applying
// Router-owned authentication, rewrite, and upstream security policy.
type Forwarder interface {
	Forward(ctx context.Context, response http.ResponseWriter, request Request)
}
