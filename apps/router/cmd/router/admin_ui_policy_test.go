package main

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"mcp-router/apps/router/internal/security"
)

func TestAdminUITarget_allowsPrivateTarget_withoutWeakeningMCPPolicy(t *testing.T) {
	// Given
	ctx := context.Background()
	target, err := url.Parse("http://10.0.0.8:8080")
	if err != nil {
		t.Fatalf("parse target: %v", err)
	}
	mcpPolicy := security.NewPolicy(security.Config{})
	if err := mcpPolicy.ValidateURL(ctx, target); !errors.Is(err, security.ErrBlockedUpstream) {
		t.Fatalf("MCP policy validation error = %v, want blocked upstream", err)
	}

	// When
	configuredTarget, _, err := newAdminUITarget(ctx, target.String())

	// Then
	if err != nil {
		t.Fatalf("new private Admin UI target: %v", err)
	}
	if configuredTarget.String() != target.String() {
		t.Fatalf("Admin UI target = %q, want %q", configuredTarget, target)
	}
}
