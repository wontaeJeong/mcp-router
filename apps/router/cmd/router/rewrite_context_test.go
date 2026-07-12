package main

import (
	"testing"

	"mcp-router/apps/router/internal/authn"
	"mcp-router/apps/router/internal/identity"
)

func TestNewRewriteContext_projects_preview_identity_with_live_claim_policy(t *testing.T) {
	// Given
	config := authn.Config{RewriteAllowedClaims: []string{"department", "profile.roles", "session_state"}, RewriteDeniedClaims: []string{"session_state", "profile.secret"}}
	sample := identity.Identity{Claims: map[string]any{"department": "engineering", "session_state": "secret", "profile": map[string]any{"roles": []any{"editor"}, "secret": "hidden"}}}

	// When
	projected := newRewriteContext(config).Project(sample)

	// Then
	if projected.Claims["department"] != "engineering" || projected.Claims["session_state"] != nil || projected.Claims["profile"].(map[string]any)["roles"] == nil || projected.Claims["profile"].(map[string]any)["secret"] != nil {
		t.Fatalf("projected claims = %#v", projected.Claims)
	}
}

func TestNewRewriteContext_projects_local_allow_all_claims_and_excludes_denied_paths(t *testing.T) {
	// Given
	config := authn.Config{RewriteAllowAllClaims: true, RewriteDeniedClaims: []string{"session_state", "profile.secret"}}
	sample := identity.Identity{Claims: map[string]any{"department": "engineering", "session_state": "secret", "profile": map[string]any{"role": "editor", "secret": "hidden"}}}

	// When
	projected := newRewriteContext(config).Project(sample)

	// Then
	profile, ok := projected.Claims["profile"].(map[string]any)
	if !ok || projected.Claims["department"] != "engineering" || projected.Claims["session_state"] != nil || profile["role"] != "editor" || profile["secret"] != nil {
		t.Fatalf("projected claims = %#v", projected.Claims)
	}
}
