package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mcp-router/apps/router/internal/rewrite"
)

func TestHTTPHandler_rewrite_context_schema_requires_admin_session_and_redacts_policy(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	handler.dependencies.RewriteContext = NewRewriteContext([]string{"department", "profile.roles", "session_state"}, []string{"session_state"}, false)
	cookie, _ := loginCookie(t, handler)

	// When
	unauthenticated := httptest.NewRecorder()
	handler.Router().ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/admin/rewrite-context-schema", nil))
	authenticated := httptest.NewRequest(http.MethodGet, "/api/admin/rewrite-context-schema", nil)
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
	response := serveAdmin(t, handler, http.MethodPost, "/api/admin/routes/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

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
	response := serveAdmin(t, handler, http.MethodPost, "/api/admin/routes/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

	// Then
	if response.Code != http.StatusUnprocessableEntity || jsonContains(response.Body.Bytes(), "detail") || strings.Contains(response.Body.String(), "invalid rewrite template") {
		t.Fatalf("preview error was not sanitized: %d %s", response.Code, response.Body.String())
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

type missingClaimRules struct{}

func (missingClaimRules) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return []rewrite.RewriteRule{{ID: "missing-claim", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}"`)}}}}, nil
}
