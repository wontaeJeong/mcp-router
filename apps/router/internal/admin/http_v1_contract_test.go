package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPHandler_exposes_PRD_v1_route_matrix(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	mcpID := "11111111-1111-4111-8111-111111111111"
	ruleID := "22222222-2222-4222-8222-222222222222"
	createMCP := `{"displayName":"Weather","mcpName":"weather","description":"","upstreamUrl":"https://example.test","upstreamAuthMode":"none","enabled":true,"requestTimeoutMs":1000,"version":0}`
	updateMCP := `{"displayName":"Preview","mcpName":"preview","description":"","upstreamUrl":"https://example.test","upstreamAuthMode":"none","enabled":true,"requestTimeoutMs":1000,"version":1}`
	writeRule := `{"name":"inject","enabled":true,"priority":1,"match":{"method":"tools/call","name":"weather"},"operations":[{"op":"set","path":"/params/arguments/source","value":"router"}],"version":1}`
	preview := `{"identity":{"sub":"preview","loginid":"preview","issuer":"issuer","groups":[]},"body":{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}}`
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "get identity", method: http.MethodGet, path: "/api/v1/me", status: http.StatusOK},
		{name: "logout", method: http.MethodPost, path: "/api/v1/logout", status: http.StatusNoContent},
		{name: "list mcps", method: http.MethodGet, path: "/api/v1/mcps", status: http.StatusOK},
		{name: "create mcp", method: http.MethodPost, path: "/api/v1/mcps", body: createMCP, status: http.StatusCreated},
		{name: "get mcp", method: http.MethodGet, path: "/api/v1/mcps/" + mcpID, status: http.StatusOK},
		{name: "update mcp", method: http.MethodPut, path: "/api/v1/mcps/" + mcpID, body: updateMCP, status: http.StatusOK},
		{name: "delete mcp", method: http.MethodDelete, path: "/api/v1/mcps/" + mcpID + "?version=1", status: http.StatusNoContent},
		{name: "connection test", method: http.MethodPost, path: "/api/v1/mcps/" + mcpID + "/connection-test", status: http.StatusOK},
		{name: "list rules", method: http.MethodGet, path: "/api/v1/mcps/" + mcpID + "/rewrite-rules", status: http.StatusOK},
		{name: "create rule", method: http.MethodPost, path: "/api/v1/mcps/" + mcpID + "/rewrite-rules", body: writeRule, status: http.StatusCreated},
		{name: "update rule", method: http.MethodPut, path: "/api/v1/mcps/" + mcpID + "/rewrite-rules/" + ruleID, body: writeRule, status: http.StatusOK},
		{name: "delete rule", method: http.MethodDelete, path: "/api/v1/mcps/" + mcpID + "/rewrite-rules/" + ruleID + "?version=1", status: http.StatusNoContent},
		{name: "preview", method: http.MethodPost, path: "/api/v1/mcps/" + mcpID + "/rewrite-preview", body: preview, status: http.StatusOK},
		{name: "rewrite context", method: http.MethodGet, path: "/api/v1/rewrite-context-schema", status: http.StatusOK},
		{name: "audit events", method: http.MethodGet, path: "/api/v1/audit-events", status: http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cookie, csrf := loginCookie(t, handler)
			// When
			response := serveAdmin(t, handler, test.method, test.path, test.body, cookie, csrf)

			// Then
			if response.Code != test.status {
				t.Fatalf("%s %s status = %d, want %d: %s", test.method, test.path, response.Code, test.status, response.Body.String())
			}
		})
	}
}

func TestHTTPHandler_rejects_legacy_admin_API_routes(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	mcpID := "11111111-1111-4111-8111-111111111111"
	ruleID := "22222222-2222-4222-8222-222222222222"
	legacyRoutes := []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/admin/me"},
		{method: http.MethodGet, path: "/api/admin/rewrite-context-schema"},
		{method: http.MethodPost, path: "/api/admin/logout"},
		{method: http.MethodGet, path: "/api/admin/routes"},
		{method: http.MethodPost, path: "/api/admin/routes"},
		{method: http.MethodGet, path: "/api/admin/routes/" + mcpID},
		{method: http.MethodPut, path: "/api/admin/routes/" + mcpID},
		{method: http.MethodDelete, path: "/api/admin/routes/" + mcpID + "?version=1"},
		{method: http.MethodPost, path: "/api/admin/routes/" + mcpID + "/connection-test"},
		{method: http.MethodGet, path: "/api/admin/routes/" + mcpID + "/rewrite-rules"},
		{method: http.MethodPost, path: "/api/admin/routes/" + mcpID + "/rewrite-rules"},
		{method: http.MethodPut, path: "/api/admin/routes/" + mcpID + "/rewrite-rules/" + ruleID},
		{method: http.MethodDelete, path: "/api/admin/routes/" + mcpID + "/rewrite-rules/" + ruleID + "?version=1"},
		{method: http.MethodPost, path: "/api/admin/routes/" + mcpID + "/rewrite-preview"},
		{method: http.MethodGet, path: "/api/admin/audit-events"},
	}

	for _, legacyRoute := range legacyRoutes {
		t.Run(legacyRoute.method+" "+legacyRoute.path, func(t *testing.T) {
			// When
			response := httptest.NewRecorder()
			handler.Router().ServeHTTP(response, httptest.NewRequest(legacyRoute.method, legacyRoute.path, nil))

			// Then
			if response.Code != http.StatusNotFound {
				t.Fatalf("legacy route %s %s status = %d, want 404", legacyRoute.method, legacyRoute.path, response.Code)
			}
		})
	}
}

func TestHTTPHandler_v1_requires_session_and_CSRF_for_every_operation(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	mcpID := "11111111-1111-4111-8111-111111111111"
	ruleID := "22222222-2222-4222-8222-222222222222"
	reads := []string{
		"/api/v1/me", "/api/v1/mcps", "/api/v1/mcps/" + mcpID,
		"/api/v1/mcps/" + mcpID + "/rewrite-rules", "/api/v1/rewrite-context-schema", "/api/v1/audit-events",
	}
	mutations := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/logout"},
		{http.MethodPost, "/api/v1/mcps"},
		{http.MethodPut, "/api/v1/mcps/" + mcpID},
		{http.MethodDelete, "/api/v1/mcps/" + mcpID + "?version=1"},
		{http.MethodPost, "/api/v1/mcps/" + mcpID + "/connection-test"},
		{http.MethodPost, "/api/v1/mcps/" + mcpID + "/rewrite-rules"},
		{http.MethodPut, "/api/v1/mcps/" + mcpID + "/rewrite-rules/" + ruleID},
		{http.MethodDelete, "/api/v1/mcps/" + mcpID + "/rewrite-rules/" + ruleID + "?version=1"},
		{http.MethodPost, "/api/v1/mcps/" + mcpID + "/rewrite-preview"},
	}

	for _, path := range reads {
		t.Run("unauthenticated "+path, func(t *testing.T) {
			// When
			response := httptest.NewRecorder()
			handler.Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

			// Then
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", response.Code)
			}
		})
	}
	for _, mutation := range mutations {
		t.Run("protected "+mutation.method+" "+mutation.path, func(t *testing.T) {
			// When
			unauthenticated := httptest.NewRecorder()
			handler.Router().ServeHTTP(unauthenticated, httptest.NewRequest(mutation.method, mutation.path, nil))
			cookie, _ := loginCookie(t, handler)
			badCSRF := serveAdmin(t, handler, mutation.method, mutation.path, `{}`, cookie, "invalid")

			// Then
			if unauthenticated.Code != http.StatusUnauthorized || badCSRF.Code != http.StatusForbidden {
				t.Fatalf("statuses = %d/%d, want 401/403", unauthenticated.Code, badCSRF.Code)
			}
		})
	}
}

func TestHTTPHandler_v1_distinguishes_malformed_and_invalid_configuration(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "malformed json", method: http.MethodPost, path: "/api/v1/mcps", body: `{`, status: http.StatusBadRequest},
		{name: "malformed mcp id", method: http.MethodGet, path: "/api/v1/mcps/not-a-uuid", status: http.StatusBadRequest},
		{name: "malformed rule id", method: http.MethodPut, path: "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-rules/not-a-uuid", body: `{}`, status: http.StatusBadRequest},
		{name: "invalid mcp configuration", method: http.MethodPost, path: "/api/v1/mcps", body: `{}`, status: http.StatusUnprocessableEntity},
		{name: "invalid rule configuration", method: http.MethodPost, path: "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-rules", body: `{}`, status: http.StatusUnprocessableEntity},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			response := serveAdmin(t, handler, test.method, test.path, test.body, cookie, csrf)

			// Then
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.status, response.Body.String())
			}
		})
	}
}

func TestHTTPHandler_v1_rejects_conflicting_rule_operations(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	body := `{"name":"invalid","enabled":true,"priority":1,"match":{},"operations":[{"op":"set","path":"/method","value":"tools/list"},{"op":"replace_body","path":"","value":{"jsonrpc":"2.0"}}],"version":0}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-rules", body, cookie, csrf)

	// Then
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422: %s", response.Code, response.Body.String())
	}
}

func TestHTTPHandler_v1_MCP_and_rule_DTOs_are_complete_and_redacted(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	mcpBody := `{"displayName":"Weather","mcpName":"weather","description":"forecast","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_bearer","upstreamSecret":{"bearerToken":"top-secret"},"enabled":true,"requestTimeoutMs":1000,"version":0}`

	// When
	mcp := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", mcpBody, cookie, csrf)

	// Then
	assertJSONKeys(t, mcp, []string{"id", "displayName", "mcpName", "description", "upstreamUrl", "upstreamAuthMode", "enabled", "requestTimeoutMs", "version", "secretConfigured", "createdAt", "updatedAt"})
	if strings.Contains(mcp.Body.String(), "top-secret") || jsonContains(mcp.Body.Bytes(), "upstreamSecret") || jsonContains(mcp.Body.Bytes(), "removeUpstreamSecret") {
		t.Fatal("MCP response exposed a write-only secret field")
	}
	ruleBody := `{"name":"inject","enabled":true,"priority":1,"match":{"method":"tools/call","name":"weather"},"operations":[{"op":"set","path":"/params/arguments/source","value":"router"}],"version":0}`
	rule := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-rules", ruleBody, cookie, csrf)
	assertJSONKeys(t, rule, []string{"id", "mcpId", "name", "enabled", "priority", "match", "operations", "usedClaims", "version", "createdAt", "updatedAt"})
	previewBody := `{"identity":{"sub":"preview","loginid":"preview","issuer":"issuer","groups":[]},"body":{"jsonrpc":"2.0","id":1,"method":"tools/list"}}`
	preview := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-preview", previewBody, cookie, csrf)
	assertJSONKeys(t, preview, []string{"matchedRules", "before", "after", "operations", "usedClaims", "warnings", "errors"})
}

func assertJSONKeys(t *testing.T, response *httptest.ResponseRecorder, keys []string) {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	for _, key := range keys {
		if _, ok := body[key]; !ok {
			t.Errorf("response missing %q: %s", key, response.Body.String())
		}
	}
}
