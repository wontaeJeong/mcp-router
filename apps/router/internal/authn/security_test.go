package authn

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"
)

func TestOIDCIDTokenValidator_limits_refreshes_for_unknown_kids(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newTestValidator(t, fixture, now)
	unknownToken := func(keyID string) string {
		header := base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, `{"alg":"RS256","kid":%q}`, keyID))
		return header + ".e30.AA"
	}

	// When
	_, firstErr := validator.Validate(context.Background(), unknownToken("missing-1"))
	_, secondErr := validator.Validate(context.Background(), unknownToken("missing-2"))

	// Then
	if !errors.Is(firstErr, ErrInvalidToken) || !errors.Is(secondErr, ErrInvalidToken) {
		t.Fatalf("unknown kid errors = %v, %v", firstErr, secondErr)
	}
	if calls := fixture.jwksCalls(); calls != 1 {
		t.Fatalf("JWKS fetches = %d, want 1", calls)
	}
}

func TestOIDCIDTokenValidator_rejects_blocked_JWKS_URL(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	fixture.jwksURL = "http://169.254.169.254/keys"
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	policy := testHTTPPolicy{
		client: fixture.server.Client(),
		validate: func(target *url.URL) error {
			if target.Hostname() == "169.254.169.254" {
				return errors.New("blocked")
			}
			return nil
		},
	}
	validator, err := NewOIDCIDTokenValidator(Config{
		Issuer: fixture.issuer, AllowedAudiences: []string{"mcp-client"}, AllowedAlgorithms: []string{"RS256"},
		LoginIDClaim: "loginid", GroupsClaim: "groups", ClockSkew: 30 * time.Second, MaxTokenAge: 15 * time.Minute,
	}, WithClock(func() time.Time { return now }), WithHTTPPolicy(policy))
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}

	// When
	_, err = validator.Validate(context.Background(), fixture.signedToken(t, "primary", map[string]any{}))

	// Then
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Validate() error = %v", err)
	}
}
