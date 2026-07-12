package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func TestPreviewAndProxy_apply_same_rules_in_same_order(t *testing.T) {
	// Given
	var received json.RawMessage
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		defer request.Body.Close()
		if err := json.NewDecoder(request.Body).Decode(&received); err != nil {
			t.Fatalf("decode upstream body: %v", err)
		}
		response.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	route := routing.Route{ID: "route-1", Slug: "example", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true}
	rules := parityRules{rules: []rewrite.RewriteRule{
		{ID: "second", RouteID: route.ID, Enabled: true, Priority: 10, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}"`)}}},
		{ID: "first", RouteID: route.ID, Enabled: true, Priority: 10, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/login", Value: json.RawMessage(`"${identity.loginid}"`)}}},
	}}
	engine := rewrite.NewEngine(rules)
	previewer, err := admin.NewRewritePreviewer(parityRoutes{route: route}, rules, engine)
	if err != nil {
		t.Fatalf("new previewer: %v", err)
	}
	body := json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}`)
	rawPrincipal := identity.Identity{Subject: "subject", LoginID: "alice", Issuer: "issuer", Claims: map[string]any{"department": "engineering", "session_state": "secret"}}
	previewPrincipal := admin.NewRewriteContext(nil, []string{"session_state"}, true).Project(rawPrincipal)
	livePrincipal := rawPrincipal
	livePrincipal.Claims = identity.ProjectClaims(rawPrincipal.Claims, nil, []string{"session_state"}, true)

	// When
	preview, err := previewer.Preview(context.Background(), admin.PreviewRequest{RouteID: route.ID, Identity: previewPrincipal, Body: body})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	newTestForwarder(t, engine).Forward(context.Background(), response, Request{HTTPRequest: request, Route: route, Identity: livePrincipal})

	// Then
	if response.Code != http.StatusNoContent || !reflect.DeepEqual(preview.MatchedRules, []string{"first", "second"}) {
		t.Fatalf("proxy status=%d preview rules=%v", response.Code, preview.MatchedRules)
	}
	var previewBody any
	var proxyBody any
	if err := json.Unmarshal(preview.After, &previewBody); err != nil {
		t.Fatalf("decode preview body: %v", err)
	}
	if err := json.Unmarshal(received, &proxyBody); err != nil {
		t.Fatalf("decode proxy body: %v", err)
	}
	if !reflect.DeepEqual(previewBody, proxyBody) {
		t.Fatalf("preview body=%s proxy body=%s", preview.After, received)
	}
}

func TestPreviewAndProxy_classify_missing_claim_without_upstream_request(t *testing.T) {
	// Given
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer upstream.Close()
	route := routing.Route{ID: "route-1", Slug: "example", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true}
	rules := parityRules{rules: []rewrite.RewriteRule{{ID: "missing-claim", RouteID: route.ID, Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}"`)}}}}}
	engine := rewrite.NewEngine(rules)
	previewer, err := admin.NewRewritePreviewer(parityRoutes{route: route}, rules, engine)
	if err != nil {
		t.Fatalf("new previewer: %v", err)
	}
	body := json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}`)

	// When
	_, previewErr := previewer.Preview(context.Background(), admin.PreviewRequest{RouteID: route.ID, Identity: identity.Identity{}, Body: body})
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	newTestForwarder(t, engine).Forward(context.Background(), response, Request{HTTPRequest: request, Route: route, Identity: identity.Identity{}})

	// Then
	if !errors.Is(previewErr, rewrite.ErrInvalidTemplate) || response.Code != http.StatusBadRequest || called {
		t.Fatalf("preview error=%v proxy status=%d upstream-called=%t", previewErr, response.Code, called)
	}
}

type parityRoutes struct{ route routing.Route }

func (repository parityRoutes) Create(context.Context, admin.RouteWrite) (admin.Route, error) {
	return admin.Route{}, admin.ErrConflict
}
func (repository parityRoutes) Get(context.Context, string) (admin.Route, error) {
	return admin.Route{ID: repository.route.ID, Slug: repository.route.Slug, UpstreamURL: repository.route.UpstreamURL, UpstreamAuthMode: repository.route.UpstreamAuthMode, Enabled: repository.route.Enabled, RequestTimeout: repository.route.RequestTimeout, Version: repository.route.Version}, nil
}
func (repository parityRoutes) List(context.Context, admin.RouteListQuery) (admin.RoutePage, error) {
	return admin.RoutePage{}, nil
}
func (repository parityRoutes) Update(context.Context, admin.RouteWrite) (admin.Route, error) {
	return admin.Route{}, admin.ErrConflict
}
func (repository parityRoutes) Delete(context.Context, string, int64) error { return admin.ErrConflict }

type parityRules struct{ rules []rewrite.RewriteRule }

func (repository parityRules) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return repository.rules, nil
}
func (repository parityRules) Create(context.Context, admin.RewriteRuleWrite) (admin.RewriteRule, error) {
	return admin.RewriteRule{}, admin.ErrRuleNotFound
}
func (repository parityRules) Get(context.Context, string, string) (admin.RewriteRule, error) {
	return admin.RewriteRule{}, admin.ErrRuleNotFound
}
func (repository parityRules) ListByRouteID(context.Context, string) ([]admin.RewriteRule, error) {
	return nil, nil
}
func (repository parityRules) Update(context.Context, admin.RewriteRuleWrite) (admin.RewriteRule, error) {
	return admin.RewriteRule{}, admin.ErrRuleNotFound
}
func (repository parityRules) Delete(context.Context, string, string, int64) error {
	return admin.ErrRuleNotFound
}
