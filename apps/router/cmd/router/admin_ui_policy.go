package main

import (
	"context"
	"fmt"
	"net/url"

	"mcp-router/apps/router/internal/security"
)

func newAdminUITarget(ctx context.Context, targetAddress string) (*url.URL, *security.Policy, error) {
	target, err := url.ParseRequestURI(targetAddress)
	if err != nil {
		return nil, nil, fmt.Errorf("parse admin web URL: %w", err)
	}
	policy := security.NewPolicy(security.Config{AllowPrivateUpstreams: true, AllowedHosts: []string{target.Hostname()}})
	if err := policy.ValidateURL(ctx, target); err != nil {
		return nil, nil, fmt.Errorf("validate admin web URL: %w", err)
	}
	return target, policy, nil
}
