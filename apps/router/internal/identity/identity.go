package identity

import "context"

// Identity is the trusted principal produced by a TokenValidator.
// Claims may contain heterogeneous OIDC values and must never be logged wholesale.
type Identity struct {
	Subject string
	LoginID string
	Issuer  string
	Groups  []string
	Claims  map[string]any
}

type contextKey struct{}

// WithContext stores a validated identity for the lifetime of a request.
func WithContext(ctx context.Context, principal *Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, principal)
}

// FromContext returns the validated request identity, when present.
func FromContext(ctx context.Context) (*Identity, bool) {
	principal, ok := ctx.Value(contextKey{}).(*Identity)
	return principal, ok
}
