package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
)

func TestHTTPHandler_rewrite_context_schema_requires_admin_session_and_redacts_policy(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	handler.dependencies.RewriteContext = NewRewriteContext([]string{"department", "profile.roles", "session_state"}, []string{"session_state"}, false)
	cookie, _ := loginCookie(t, handler)

	// When
	unauthenticated := httptest.NewRecorder()
	handler.Router().ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/v1/rewrite-context-schema", nil))
	authenticated := httptest.NewRequest(http.MethodGet, "/api/v1/rewrite-context-schema", nil)
	authenticated.AddCookie(cookie)
	response := httptest.NewRecorder()
	handler.Router().ServeHTTP(response, authenticated)

	// Then
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", unauthenticated.Code)
	}
	if response.Code != http.StatusOK {
		t.Fatalf("schema status = %d: %s", response.Code, response.Body.String())
	}
	var schema rewriteContextSchemaResponse
	if err := json.Unmarshal(response.Body.Bytes(), &schema); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	if !hasSchemaKey(schema.Entries, "${claims.department}") || !hasSchemaKey(schema.Entries, "${claims.profile.roles}") {
		t.Fatalf("allowed custom schema entries missing: %#v", schema.Entries)
	}
	if hasSchemaKey(schema.Entries, "${claims.session_state}") || jsonContains(response.Body.Bytes(), "values") || jsonContains(response.Body.Bytes(), "claims") {
		t.Fatalf("schema disclosed policy or values: %s", response.Body.String())
	}
}

func TestHTTPHandler_rule_response_reports_bounded_template_keys(t *testing.T) {
	// Given
	rule := RewriteRule{ID: "22222222-2222-4222-8222-222222222222", RouteID: "11111111-1111-4111-8111-111111111111", Name: "claims", Enabled: true,
		Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}-${identity.loginid}"`)}}}

	// When
	response := mapRule(rule)

	// Then
	if len(response.UsedClaims) != 2 || response.UsedClaims[0] != "${claims.department}" || response.UsedClaims[1] != "${identity.loginid}" {
		t.Fatalf("used claims = %#v", response.UsedClaims)
	}
}

func TestDecodePreview_projects_sample_claims_and_sanitizes_missing_claim_errors(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	handler.dependencies.RewriteContext = NewRewriteContext([]string{"department"}, []string{"session_state"}, false)
	cookie, csrf := loginCookie(t, handler)
	body := `{"identity":{"sub":"sample","loginid":"alice","issuer":"issuer","audience":["client"],"username":"alice","email":"alice@example.test","groups":["users"],"roles":["editor"],"claims":{"department":"engineering","session_state":"secret"}},"body":{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

	// Then
	if response.Code != http.StatusOK {
		t.Fatalf("preview status = %d: %s", response.Code, response.Body.String())
	}
}

func TestRewriteContext_projects_only_allowlisted_sample_claims(t *testing.T) {
	// Given
	context := NewRewriteContext([]string{"department", "profile.roles"}, []string{"profile.secret"}, false)
	sample := previewRequest{Identity: previewIdentity{Subject: "sample", LoginID: "alice", Issuer: "issuer", Claims: map[string]any{"department": "engineering", "profile": map[string]any{"roles": []any{"editor"}, "secret": "hidden"}}}}.IdentityValue()

	// When
	projected := context.Project(sample)

	// Then
	if projected.Claims["department"] != "engineering" || projected.Claims["profile"].(map[string]any)["secret"] != nil {
		t.Fatalf("sample claims were not safely projected: %#v", projected.Claims)
	}
}

func TestRewriteContext_denies_fixed_aliases_in_schema_projection_and_validation(t *testing.T) {
	// Given
	context := NewRewriteContext([]string{"email", "groups", "roles"}, []string{"email", "groups", "roles"}, false)
	sample := identity.Identity{Email: "alice@example.test", Groups: []string{"operators"}, Roles: []string{"editor"}, Claims: map[string]any{
		"email": "alice@example.test", "groups": []any{"operators"}, "roles": []any{"editor"},
	}}
	deniedTemplates := []string{"${identity.email}", "${identity.groups}", "${identity.roles}"}

	// When
	projected := context.Project(sample)
	schema := context.Schema()

	// Then
	if projected.Email != "" || len(projected.Groups) != 0 || len(projected.Roles) != 0 || len(projected.Claims) != 0 {
		t.Fatalf("denied aliases were projected: %#v", projected)
	}
	for _, template := range deniedTemplates {
		if hasSchemaEntry(schema, template) {
			t.Fatalf("denied schema entry %q was exposed", template)
		}
		operation := rewrite.RewriteOperation{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"` + template + `"`)}
		if context.Validate(operation) == nil {
			t.Fatalf("denied fixed template %q was accepted", template)
		}
	}
	if !hasSchemaEntry(schema, "${identity.loginid}") {
		t.Fatal("unrelated fixed schema entry was removed")
	}
}

func TestHTTPHandler_preview_returns_sanitized_error_for_missing_claim(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	previewer, err := NewRewritePreviewer(handler.dependencies.Routes, handler.dependencies.Rules, rewrite.NewEngine(missingClaimRules{}))
	if err != nil {
		t.Fatalf("new rewrite previewer: %v", err)
	}
	handler.dependencies.Preview = previewer
	cookie, csrf := loginCookie(t, handler)
	body := `{"identity":{"sub":"sample","loginid":"alice","issuer":"issuer","groups":[]},"body":{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

	// Then
	if response.Code != http.StatusUnprocessableEntity || jsonContains(response.Body.Bytes(), "detail") || strings.Contains(response.Body.String(), "invalid rewrite template") {
		t.Fatalf("preview error was not sanitized: %d %s", response.Code, response.Body.String())
	}
}

func TestHTTPHandler_preview_reports_executed_used_claims_and_empty_errors(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	previewer, err := NewRewritePreviewer(handler.dependencies.Routes, handler.dependencies.Rules, rewrite.NewEngine(previewClaimRules{}))
	if err != nil {
		t.Fatalf("new rewrite previewer: %v", err)
	}
	handler.dependencies.Preview = previewer
	handler.dependencies.RewriteContext = NewRewriteContext([]string{"department"}, nil, false)
	cookie, csrf := loginCookie(t, handler)
	body := `{"identity":{"sub":"sample","loginid":"alice","issuer":"issuer","groups":[],"claims":{"department":"engineering"}},"body":{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

	// Then
	if response.Code != http.StatusOK {
		t.Fatalf("preview status = %d: %s", response.Code, response.Body.String())
	}
	var result previewResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	if len(result.UsedClaims) != 1 || result.UsedClaims[0] != "${claims.department}" || result.Errors == nil || len(result.Errors) != 0 {
		t.Fatalf("used claims=%#v errors=%#v", result.UsedClaims, result.Errors)
	}
}

func TestHTTPHandler_preview_returns_sanitized_error_for_invalid_persisted_rule(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	previewer, err := NewRewritePreviewer(handler.dependencies.Routes, handler.dependencies.Rules, rewrite.NewEngine(invalidPreviewRules{}))
	if err != nil {
		t.Fatalf("new rewrite previewer: %v", err)
	}
	handler.dependencies.Preview = previewer
	cookie, csrf := loginCookie(t, handler)
	body := `{"identity":{"sub":"sample","loginid":"alice","issuer":"issuer","groups":[]},"body":{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

	// Then
	if response.Code != http.StatusUnprocessableEntity || jsonContains(response.Body.Bytes(), "detail") {
		t.Fatalf("invalid persisted rule was not sanitized: %d %s", response.Code, response.Body.String())
	}
}

func hasSchemaKey(entries []rewriteContextSchemaEntry, key string) bool {
	for _, entry := range entries {
		if entry.Key == key {
			return true
		}
	}
	return false
}

func hasSchemaEntry(entries []RewriteContextSchemaEntry, key string) bool {
	for _, entry := range entries {
		if entry.Key == key {
			return true
		}
	}
	return false
}

type missingClaimRules struct{}

func (missingClaimRules) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return []rewrite.RewriteRule{{ID: "missing-claim", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}"`)}}}}, nil
}

type previewClaimRules struct{}

func (previewClaimRules) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return []rewrite.RewriteRule{{ID: "used-claim", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}"`)}}}}, nil
}

type invalidPreviewRules struct{}

func (invalidPreviewRules) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return []rewrite.RewriteRule{{ID: "invalid", Enabled: true, Operations: []rewrite.RewriteOperation{
		{Op: rewrite.OperationSet, Path: "/method", Value: json.RawMessage(`"tools/list"`)},
		{Op: rewrite.OperationReplaceBody, Path: "", Value: json.RawMessage(`{"jsonrpc":"2.0"}`)},
	}}}, nil
}
