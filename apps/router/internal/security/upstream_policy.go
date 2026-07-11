package security

import (
	"context"
	"net/url"
)

// UpstreamPolicy is shared by proxying and Admin connection tests so both use
// the same DNS, redirect, and dial-time SSRF decisions.
type UpstreamPolicy interface {
	ValidateURL(ctx context.Context, target *url.URL) error
}
