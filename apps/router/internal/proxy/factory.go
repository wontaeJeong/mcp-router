package proxy

import (
	"context"
	"net/http"

	"mcp-router/apps/router/internal/routing"
)

type Request = routing.ForwardRequest

// Forwarder preserves the inbound HTTP/MCP transport semantics while applying
// Router-owned authentication, rewrite, and upstream security policy.
type Forwarder interface {
	Forward(ctx context.Context, response http.ResponseWriter, request Request)
}
