package admin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"mcp-router/apps/router/internal/audit"
)

func TestHTTPHandler_callback_rejects_state_nonce_and_non_admin(t *testing.T) {
	// Given
	handler, states := newHTTPHandler(t, fakeOIDC{claims: OIDCClaims{Subject: "subject", Nonce: "wrong", Values: claims("alice", []string{"admins"})}})
	state, err := states.Create(time.Now())
	if err != nil {
		t.Fatalf("create state: %v", err)
	}

	// When
	invalid := httptest.NewRecorder()
	handler.Router().ServeHTTP(invalid, httptest.NewRequest(http.MethodGet, "https://router.test/admin/oidc/callback?state=other&code=code", nil))
	nonce := httptest.NewRecorder()
	handler.Router().ServeHTTP(nonce, httptest.NewRequest(http.MethodGet, "https://router.test/admin/oidc/callback?state="+state.State+"&code=code", nil))

	// Then
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("state status = %d", invalid.Code)
	}
	if nonce.Code != http.StatusUnauthorized {
		t.Fatalf("nonce status = %d", nonce.Code)
	}
	nonAdminState, err := states.Create(time.Now())
	if err != nil {
		t.Fatalf("create non-admin state: %v", err)
	}
	handler.dependencies.OIDC = fakeOIDC{claims: OIDCClaims{Subject: "subject", Nonce: nonAdminState.Nonce, Values: claims("alice", []string{"users"})}}
	nonAdmin := httptest.NewRecorder()
	handler.Router().ServeHTTP(nonAdmin, httptest.NewRequest(http.MethodGet, "https://router.test/admin/oidc/callback?state="+nonAdminState.State+"&code=code", nil))
	if nonAdmin.Code != http.StatusForbidden {
		t.Fatalf("non-admin status = %d", nonAdmin.Code)
	}
}

func TestHTTPHandler_callback_rejects_non_matching_redirect_URL(t *testing.T) {
	// Given
	handler, states := newHTTPHandler(t, fakeOIDC{})
	state, err := states.Create(time.Now())
	if err != nil {
		t.Fatalf("create state: %v", err)
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "https://other.test/admin/oidc/callback?state="+state.State+"&code=code", nil)

	// When
	handler.Router().ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusBadRequest {
		t.Fatalf("callback status = %d, want 400", response.Code)
	}
}

func TestHTTPHandler_callback_acceptsForwardedHTTPSFromConfiguredTrustedProxy(t *testing.T) {
	// Given
	handler, states := newHTTPHandler(t, fakeOIDC{})
	state, err := states.Create(time.Now())
	if err != nil {
		t.Fatalf("create state: %v", err)
	}
	handler.dependencies.OIDC = fakeOIDC{claims: OIDCClaims{Subject: "subject", Nonce: state.Nonce, Values: claims("alice", []string{"admins"})}}
	handler.dependencies.TrustedProxyCIDRs = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	request := httptest.NewRequest(http.MethodGet, "http://router.test/admin/oidc/callback?state="+state.State+"&code=code", nil)
	request.RemoteAddr = "10.0.0.12:4321"
	request.Header.Set("X-Forwarded-Proto", "https")
	response := httptest.NewRecorder()

	// When
	handler.Router().ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusFound || response.Header().Get("Location") != "/admin/" {
		t.Fatalf("callback response = %d, location %q", response.Code, response.Header().Get("Location"))
	}
}

func TestHTTPHandler_create_route_redacts_secret_and_maps_conflict(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	body := `{"mcpName":"weather","displayName":"Weather","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_bearer","upstreamSecret":{"bearerToken":"secret"},"enabled":true,"requestTimeoutMs":1000,"version":0}`

	// When
	created := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", body, cookie, csrf)
	conflict := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", body, cookie, csrf)

	// Then
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", created.Code, created.Body.String())
	}
	if jsonContains(created.Body.Bytes(), "upstreamSecret") {
		t.Fatal("response exposed upstream secret")
	}
	if conflict.Code != http.StatusConflict {
		t.Fatalf("conflict status = %d", conflict.Code)
	}
}

func TestHTTPHandler_mutation_rejects_csrf_and_preview_returns_adapter_result(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	invalid := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", `{}`, cookie, "wrong")
	body := `{"identity":{"sub":"preview","loginid":"preview","issuer":"issuer","groups":[]},"body":{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}}`

	// When
	preview := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps/11111111-1111-4111-8111-111111111111/rewrite-preview", body, cookie, csrf)

	// Then
	if invalid.Code != http.StatusForbidden {
		t.Fatalf("csrf status = %d", invalid.Code)
	}
	if preview.Code != http.StatusOK || !jsonContains(preview.Body.Bytes(), "matchedRules") {
		t.Fatalf("preview = %d: %s", preview.Code, preview.Body.String())
	}
}

func TestHTTPHandler_lists_audit_with_pagination_cursor(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	handler.dependencies.Audit = auditRepo{page: audit.Page{Items: []audit.Event{{ID: "11111111-1111-4111-8111-111111111111", Action: "route.create", CreatedAt: time.Now()}}, NextCursor: &audit.Cursor{ID: "22222222-2222-4222-8222-222222222222", CreatedAt: time.Now()}}}
	cookie, _ := loginCookie(t, handler)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events?limit=1", nil)
	request.AddCookie(cookie)
	response := httptest.NewRecorder()

	// When
	handler.Router().ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusOK || !jsonContains(response.Body.Bytes(), "nextCursor") {
		t.Fatalf("audit response = %d: %s", response.Code, response.Body.String())
	}
}

func TestPolicyConnectionTester_requires_policy_before_safe_probe(t *testing.T) {
	// Given
	probe := &probe{result: ConnectionResult{TCPConnected: true, HTTPResponded: true, Latency: time.Millisecond}}
	tester, err := NewPolicyConnectionTester(policy{err: errors.New("deny")}, probe)
	if err != nil {
		t.Fatalf("new tester: %v", err)
	}

	// When
	result := tester.Test(context.Background(), "https://example.test")

	// Then
	if result.PolicyAllowed || result.ErrorCode != "policy_denied" || probe.calls != 0 {
		t.Fatalf("unsafe probe result = %#v, calls=%d", result, probe.calls)
	}
}
