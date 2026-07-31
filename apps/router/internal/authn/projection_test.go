package authn

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestOIDCIDTokenValidator_projects_allowlisted_verified_claims(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newProjectionValidator(t, fixture, now)
	token := fixture.signedToken(t, "primary", map[string]any{
		"email": "alice@example.test", "department": "operations", "enabled": true,
		"realm_access":  map[string]any{"roles": []string{"editor", "operator"}, "secret": "hidden"},
		"session_state": "hidden",
	})

	// When
	principal, err := validator.Validate(context.Background(), token)

	// Then
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if principal.Email != "alice@example.test" || len(principal.Roles) != 2 || principal.Roles[0] != "editor" {
		t.Fatalf("fixed aliases = %#v", principal)
	}
	if principal.Claims["department"] != "operations" || principal.Claims["enabled"] != true {
		t.Fatalf("custom claims = %#v", principal.Claims)
	}
	realmAccess, ok := principal.Claims["realm_access"].(map[string]any)
	if !ok || realmAccess["secret"] != nil {
		t.Fatalf("nested projection = %#v", principal.Claims)
	}
	roles, ok := realmAccess["roles"].([]any)
	if !ok || roles[0] != "editor" {
		t.Fatalf("nested roles = %#v", realmAccess)
	}
	if _, found := principal.Claims["session_state"]; found {
		t.Fatalf("denied claim projected: %#v", principal.Claims)
	}
}

func TestOIDCIDTokenValidator_denies_fixed_rewrite_aliases(t *testing.T) {
	// Given
	tests := []struct {
		name       string
		denied     string
		wantEmail  string
		wantGroups int
		wantRoles  int
	}{
		{name: "email", denied: "email", wantGroups: 2, wantRoles: 2},
		{name: "groups", denied: "groups", wantEmail: "alice@example.test", wantRoles: 2},
		{name: "roles", denied: "roles", wantEmail: "alice@example.test", wantGroups: 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newOIDCFake(t)
			now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
			validator := newProjectionValidator(t, fixture, now)
			validator.config.RewriteAllowedClaims = append(validator.config.RewriteAllowedClaims, test.denied)
			validator.config.RewriteDeniedClaims = append(validator.config.RewriteDeniedClaims, test.denied)
			token := fixture.signedToken(t, "primary", map[string]any{
				"email":        "alice@example.test",
				"realm_access": map[string]any{"roles": []string{"editor", "operator"}},
			})

			// When
			principal, err := validator.Validate(context.Background(), token)

			// Then
			if err != nil {
				t.Fatalf("validate token: %v", err)
			}
			if principal.Email != test.wantEmail || len(principal.Groups) != test.wantGroups || len(principal.Roles) != test.wantRoles {
				t.Fatalf("fixed aliases = %#v", principal)
			}
			if _, found := principal.Claims[test.denied]; found {
				t.Fatalf("denied custom claim projected: %#v", principal.Claims)
			}
		})
	}
}

func TestOIDCIDTokenValidator_does_not_project_claims_when_validation_fails(t *testing.T) {
	// Given
	fixture := newOIDCFake(t)
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	validator := newProjectionValidator(t, fixture, now)
	tests := []struct {
		name  string
		token func() string
	}{
		{name: "signature", token: func() string { return fixture.signedToken(t, "primary", map[string]any{"department": "ops"}) + "x" }},
		{name: "issuer", token: func() string {
			return fixture.signedToken(t, "primary", map[string]any{"iss": "https://attacker.example", "department": "ops"})
		}},
		{name: "audience", token: func() string {
			return fixture.signedToken(t, "primary", map[string]any{"aud": "attacker", "department": "ops"})
		}},
		{name: "date", token: func() string {
			return fixture.signedToken(t, "primary", map[string]any{"exp": now.Add(-time.Minute).Unix(), "department": "ops"})
		}},
		{name: "algorithm", token: func() string {
			return fixture.signedTokenWithAlgorithm(t, "primary", "HS256", map[string]any{"department": "ops"})
		}},
		{name: "subject", token: func() string {
			return fixture.signedToken(t, "primary", map[string]any{"sub": "", "department": "ops"})
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			principal, err := validator.Validate(context.Background(), test.token())

			// Then
			if !errors.Is(err, ErrInvalidToken) || principal != nil {
				t.Fatalf("principal = %#v, error = %v", principal, err)
			}
		})
	}
}

func newProjectionValidator(t *testing.T, fixture *oidcFake, now time.Time) *OIDCIDTokenValidator {
	t.Helper()
	validator, err := NewOIDCIDTokenValidator(Config{
		Issuer: fixture.issuer, AllowedAudiences: []string{"mcp-client"}, AllowedAlgorithms: []string{"RS256"},
		LoginIDClaim: "loginid", GroupsClaim: "groups", RolesClaim: "realm_access.roles",
		RewriteAllowedClaims: []string{"department", "enabled", "realm_access.roles", "email"},
		RewriteDeniedClaims:  []string{"session_state", "realm_access.secret"}, ClockSkew: 30 * time.Second, MaxTokenAge: 15 * time.Minute,
	}, WithClock(func() time.Time { return now }), WithHTTPPolicy(testHTTPPolicy{client: fixture.server.Client()}))
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	return validator
}

func TestProjection_preserves_json_number_type(t *testing.T) {
	// Given
	claims := map[string]any{"employee_id": json.Number("42")}

	// When
	projected := projectClaims(claims, Config{RewriteAllowedClaims: []string{"employee_id"}})

	// Then
	if value, ok := projected["employee_id"].(json.Number); !ok || value.String() != "42" {
		t.Fatalf("projected employee id = %#v", projected)
	}
}
