package routing

import (
	"context"
	"errors"
	"net/http"
	"time"

	"mcp-router/apps/router/internal/identity"
)

var ErrRouteNotFound = errors.New("route not found")

type UpstreamAuthMode string

const (
	UpstreamAuthNone          UpstreamAuthMode = "none"
	UpstreamAuthStaticBearer  UpstreamAuthMode = "static_bearer"
	UpstreamAuthStaticHeaders UpstreamAuthMode = "static_headers"
)

type Route struct {
	ID               string
	Slug             string
	DisplayName      string
	Description      string
	UpstreamURL      string
	UpstreamAuthMode UpstreamAuthMode
	EncryptedSecret  []byte
	Enabled          bool
	RequestTimeout   time.Duration
	Version          int64
}

// Resolver is the read contract needed by the public MCP request pipeline.
type Resolver interface {
	ResolveBySlug(ctx context.Context, slug string) (Route, error)
}

// ForwardRequest is the route-selected input passed to the transparent proxy.
type ForwardRequest struct {
	HTTPRequest *http.Request
	Identity    identity.Identity
	Route       Route
	RequestID   string
}

type Forwarder interface {
	Forward(ctx context.Context, response http.ResponseWriter, request ForwardRequest)
}
