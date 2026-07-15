package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/security"
)

var ErrMissingAdapter = errors.New("admin: required adapter is missing")

type ConnectionResult struct {
	PolicyAllowed bool
	TCPConnected  bool
	TLSConnected  bool
	HTTPResponded bool
	Latency       time.Duration
	StatusCode    *int
	ContentType   string
	ErrorCode     string
}

// PolicyAwareProbe must use the Router core's policy-controlled resolver,
// redirect handling, and dialer so every selected address is checked again at
// dial time. Implementations backed by an unrestricted http.Client are invalid.
type PolicyAwareProbe interface {
	Probe(ctx context.Context, target *url.URL) (ConnectionResult, error)
}

type ConnectionTester interface {
	Test(ctx context.Context, upstreamURL string) ConnectionResult
}

type PolicyConnectionTester struct {
	policy security.UpstreamPolicy
	probe  PolicyAwareProbe
}

func NewPolicyConnectionTester(policy security.UpstreamPolicy, probe PolicyAwareProbe) (*PolicyConnectionTester, error) {
	if policy == nil || probe == nil {
		return nil, ErrMissingAdapter
	}
	return &PolicyConnectionTester{policy: policy, probe: probe}, nil
}

func (tester *PolicyConnectionTester) Test(ctx context.Context, upstreamURL string) ConnectionResult {
	target, err := url.ParseRequestURI(upstreamURL)
	if err != nil || target.Scheme == "" || target.Host == "" {
		return ConnectionResult{ErrorCode: "invalid_upstream_url"}
	}
	if err := tester.policy.ValidateURL(ctx, target); err != nil {
		return ConnectionResult{ErrorCode: "policy_denied"}
	}
	result, err := tester.probe.Probe(ctx, target)
	result.PolicyAllowed = true
	if err != nil && result.ErrorCode == "" {
		result.ErrorCode = "probe_failed"
	}
	return result
}

type PreviewRequest struct {
	RouteID  string
	Identity identity.Identity
	Body     json.RawMessage
}

type PreviewResult struct {
	MatchedRules []string
	Before       json.RawMessage
	After        json.RawMessage
	Operations   []rewrite.RewriteOperation
	UsedClaims   []string
	Warnings     []string
	Errors       []string
}

type Previewer interface {
	Preview(ctx context.Context, request PreviewRequest) (PreviewResult, error)
}

type RewritePreviewer struct {
	routes RouteRepository
	rules  RewriteRuleRepository
	engine rewrite.Engine
}

func NewRewritePreviewer(routes RouteRepository, rules RewriteRuleRepository, engine rewrite.Engine) (*RewritePreviewer, error) {
	if routes == nil || rules == nil || engine == nil {
		return nil, ErrMissingAdapter
	}
	return &RewritePreviewer{routes: routes, rules: rules, engine: engine}, nil
}

func (previewer *RewritePreviewer) Preview(ctx context.Context, request PreviewRequest) (PreviewResult, error) {
	route, err := previewer.routes.Get(ctx, request.RouteID)
	if err != nil {
		return PreviewResult{}, fmt.Errorf("get preview route: %w", err)
	}
	result, err := previewer.engine.Rewrite(ctx, rewrite.Request{Body: request.Body, Identity: request.Identity,
		Route: adminRouteToRoutingRoute(route), RequestID: "admin-preview"})
	if err != nil {
		return PreviewResult{}, fmt.Errorf("preview rewrite: %w", err)
	}
	return PreviewResult{MatchedRules: result.MatchedRules, Before: append(json.RawMessage(nil), request.Body...),
		After: append(json.RawMessage(nil), result.Body...), Operations: result.Operations, UsedClaims: usedClaims(result.Operations),
		Warnings: append([]string{}, result.Warnings...), Errors: []string{}}, nil
}

func adminRouteToRoutingRoute(route Route) routing.Route {
	return routing.Route{ID: route.ID, Slug: route.Slug, DisplayName: route.DisplayName, Description: route.Description,
		UpstreamURL: route.UpstreamURL, UpstreamAuthMode: route.UpstreamAuthMode, Enabled: route.Enabled,
		RequestTimeout: route.RequestTimeout, Version: route.Version}
}
