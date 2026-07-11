package authn

import (
	"context"

	"mcp-router/apps/router/internal/identity"
)

// TokenValidator isolates the current OIDC ID Token Bearer Mode from future
// access-token validation strategies.
type TokenValidator interface {
	Validate(ctx context.Context, rawToken string) (*identity.Identity, error)
}
