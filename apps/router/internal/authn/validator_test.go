package authn

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOIDCIDTokenValidator_accepts_valid_token(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newTestValidator(t, fixture, now)
	token := fixture.signedToken(t, "primary", map[string]any{})

	// When
	principal, err := validator.Validate(context.Background(), token)

	// Then
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if principal.Subject != "subject-1" || principal.LoginID != "alice" || principal.Issuer != fixture.issuer {
		t.Fatalf("unexpected principal: %#v", principal)
	}
	if len(principal.Groups) != 2 || principal.Groups[0] != "operators" || principal.Groups[1] != "developers" {
		t.Fatalf("unexpected groups: %#v", principal.Groups)
	}
}

func TestOIDCIDTokenValidator_rejects_invalid_claims(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newTestValidator(t, fixture, now)
	tests := []struct {
		name   string
		claims map[string]any
	}{
		{name: "expired", claims: map[string]any{"exp": now.Add(-31 * time.Second).Unix()}},
		{name: "wrong issuer", claims: map[string]any{"iss": "https://attacker.example"}},
		{name: "wrong audience", claims: map[string]any{"aud": "another-client"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			_, err := validator.Validate(context.Background(), fixture.signedToken(t, "primary", test.claims))

			// Then
			if !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("expected invalid token error, got %v", err)
			}
		})
	}
}

func TestOIDCIDTokenValidator_refreshes_JWKS_for_unknown_kid(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newTestValidator(t, fixture, now)
	first := fixture.signedToken(t, "primary", map[string]any{})
	if _, err := validator.Validate(context.Background(), first); err != nil {
		t.Fatalf("validate initial token: %v", err)
	}
	fixture.rotateKey(t, "rotated")

	// When
	principal, err := validator.Validate(context.Background(), fixture.signedToken(t, "rotated", map[string]any{}))

	// Then
	if err != nil {
		t.Fatalf("validate rotated token: %v", err)
	}
	if principal.Subject != "subject-1" {
		t.Fatalf("unexpected principal subject: %q", principal.Subject)
	}
	if calls := fixture.jwksCalls(); calls != 2 {
		t.Fatalf("expected two JWKS fetches, got %d", calls)
	}
}

func TestOIDCIDTokenValidator_accepts_standard_discovery_extra_fields(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	fixture.discoveryExtras = map[string]any{"authorization_endpoint": fixture.issuer + "/authorize"}
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newTestValidator(t, fixture, now)

	// When
	_, err := validator.Validate(context.Background(), fixture.signedToken(t, "primary", map[string]any{}))

	// Then
	if err != nil {
		t.Fatalf("validate token with standard discovery fields: %v", err)
	}
}

func TestOIDCIDTokenValidator_rejects_azp_outside_token_audiences(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator, err := NewOIDCIDTokenValidator(Config{
		Issuer:            fixture.issuer,
		AllowedAudiences:  []string{"mcp-client", "other-client"},
		AllowedAlgorithms: []string{"RS256"},
		LoginIDClaim:      "loginid",
		GroupsClaim:       "groups",
		ClockSkew:         30 * time.Second,
		MaxTokenAge:       15 * time.Minute,
	}, WithClock(func() time.Time { return now }), WithHTTPPolicy(testHTTPPolicy{client: fixture.server.Client()}))
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	token := fixture.signedToken(t, "primary", map[string]any{
		"aud": []string{"mcp-client", "unrelated-client"},
		"azp": "other-client",
	})

	// When
	_, err = validator.Validate(context.Background(), token)

	// Then
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected invalid token error, got %v", err)
	}
}

func TestOIDCIDTokenValidator_rejects_disallowed_algorithm(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newTestValidator(t, fixture, now)
	token := fixture.signedTokenWithAlgorithm(t, "primary", "HS256", map[string]any{})

	// When
	_, err := validator.Validate(context.Background(), token)

	// Then
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected invalid token error, got %v", err)
	}
}
