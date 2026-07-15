package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPHandler_admin_can_login_and_create_route(t *testing.T) {
	// Given
	handler, states := newHTTPHandler(t, fakeOIDC{})
	state, err := states.Create(time.Now())
	if err != nil {
		t.Fatalf("create OIDC state: %v", err)
	}
	handler.dependencies.OIDC = fakeOIDC{claims: OIDCClaims{Subject: "subject", Nonce: state.Nonce, Values: claims("alice", []string{"admins"})}}
	callback := httptest.NewRecorder()
	handler.Router().ServeHTTP(callback, httptest.NewRequest(http.MethodGet,
		"https://router.test/admin/oidc/callback?state="+state.State+"&code=authorization-code", nil))
	if callback.Code != http.StatusFound {
		t.Fatalf("callback status = %d: %s", callback.Code, callback.Body.String())
	}
	cookies := callback.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("callback cookies = %d, want 1", len(cookies))
	}

	meRequest := httptest.NewRequest(http.MethodGet, "http://router.test/api/v1/me", nil)
	meRequest.AddCookie(cookies[0])
	me := httptest.NewRecorder()
	handler.Router().ServeHTTP(me, meRequest)
	if me.Code != http.StatusOK {
		t.Fatalf("me status = %d: %s", me.Code, me.Body.String())
	}
	var identity adminIdentityResponse
	if err := json.Unmarshal(me.Body.Bytes(), &identity); err != nil {
		t.Fatalf("decode me response: %v", err)
	}

	// When
	body := `{"mcpName":"weather","displayName":"Weather","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_bearer","upstreamSecret":{"bearerToken":"secret"},"enabled":true,"requestTimeoutMs":1000,"version":0}`
	create := httptest.NewRequest(http.MethodPost, "http://router.test/api/v1/mcps", strings.NewReader(body))
	create.AddCookie(cookies[0])
	create.Header.Set("Origin", "http://router.test")
	create.Header.Set("X-CSRF-Token", identity.CSRFToken)
	created := httptest.NewRecorder()
	handler.Router().ServeHTTP(created, create)

	// Then
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", created.Code, created.Body.String())
	}
	if jsonContains(created.Body.Bytes(), "upstreamSecret") {
		t.Fatal("route response exposed upstream secret")
	}
	badCSRF := httptest.NewRequest(http.MethodPost, "http://router.test/api/v1/mcps", strings.NewReader(body))
	badCSRF.AddCookie(cookies[0])
	badCSRF.Header.Set("Origin", "http://router.test")
	badCSRF.Header.Set("X-CSRF-Token", "invalid")
	denied := httptest.NewRecorder()
	handler.Router().ServeHTTP(denied, badCSRF)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("bad CSRF status = %d, want 403", denied.Code)
	}
}
