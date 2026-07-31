package admin

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"mcp-router/apps/router/internal/audit"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/security"
	"mcp-router/apps/router/internal/session"
)

type fakeOIDC struct{ claims OIDCClaims }

func (fakeOIDC) AuthorizationURL(OIDCState) string { return "https://issuer.test/authorize" }
func (client fakeOIDC) Exchange(context.Context, string, string) (OIDCClaims, error) {
	return client.claims, nil
}
func claims(login string, groups []string) map[string]json.RawMessage {
	return map[string]json.RawMessage{"preferred_username": json.RawMessage(`"` + login + `"`), "groups": mustJSON(groups)}
}
func mustJSON(value any) json.RawMessage {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return encoded
}

func newHTTPHandler(t *testing.T, client fakeOIDC) (*HTTPHandler, *StateStore) {
	t.Helper()
	repository := &sessionRepo{values: map[string]session.Session{}}
	manager, err := session.NewManager(repository, session.Config{IdleTimeout: time.Hour, AbsoluteTTL: 2 * time.Hour,
		TouchInterval: time.Hour, Cookie: session.CookieConfig{Mode: session.CookieModeLocalHTTP, Name: "admin"}, Random: rand.Reader})
	if err != nil {
		t.Fatalf("new session manager: %v", err)
	}
	states := NewStateStore(StateStoreConfig{TTL: time.Minute, Random: rand.Reader})
	routes := &routeRepo{routes: map[string]Route{"11111111-1111-4111-8111-111111111111": {
		ID: "11111111-1111-4111-8111-111111111111", Slug: "preview", UpstreamURL: "https://example.test", Enabled: true}}}
	handler, err := NewHTTPHandler(HTTPDependencies{OIDC: client, OIDCConfig: OIDCConfig{Issuer: "https://issuer.test",
		ClientID: "client", ClientSecret: "secret", RedirectURL: "https://router.test/admin/oidc/callback",
		AllowedGroups: []string{"admins"}, GroupsClaim: "groups", LoginIDClaim: "preferred_username"}, States: states,
		Sessions: manager, Routes: routes, Rules: ruleRepo{}, Audit: auditRepo{}, Connection: connection{}, Preview: previewer{}})
	if err != nil {
		t.Fatalf("new HTTP handler: %v", err)
	}
	return handler, states
}

func loginCookie(t *testing.T, handler *HTTPHandler) (*http.Cookie, string) {
	t.Helper()
	result, err := handler.dependencies.Sessions.Login(context.Background(), session.Identity{Subject: "admin", LoginID: "admin", Groups: []string{"admins"}})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return result.Cookie, result.CSRFToken
}
func serveAdmin(t *testing.T, handler *HTTPHandler, method string, path string, body string, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "http://router.test"+path, strings.NewReader(body))
	request.Host = "router.test"
	request.AddCookie(cookie)
	request.Header.Set("Origin", "http://router.test")
	request.Header.Set(session.CSRFHeaderName, csrf)
	response := httptest.NewRecorder()
	handler.Router().ServeHTTP(response, request)
	return response
}
func jsonContains(value []byte, key string) bool {
	var body map[string]json.RawMessage
	return json.Unmarshal(value, &body) == nil && body[key] != nil
}

type sessionRepo struct{ values map[string]session.Session }

func (repo *sessionRepo) Create(_ context.Context, value session.Session) error {
	repo.values[string(value.IDHash)] = value
	return nil
}
func (repo *sessionRepo) Rotate(_ context.Context, previous []byte, next session.Session) error {
	delete(repo.values, string(previous))
	repo.values[string(next.IDHash)] = next
	return nil
}
func (repo *sessionRepo) FindByIDHash(_ context.Context, hash []byte) (session.Session, error) {
	value, ok := repo.values[string(hash)]
	if !ok {
		return session.Session{}, session.ErrNotFound
	}
	return value, nil
}
func (repo *sessionRepo) FindActiveByIDHash(ctx context.Context, hash []byte, now time.Time) (session.Session, error) {
	value, err := repo.FindByIDHash(ctx, hash)
	if err != nil || !value.ExpiresAt.After(now) || !value.AbsoluteExpiresAt.After(now) {
		return session.Session{}, session.ErrNotFound
	}
	return value, nil
}
func (repo *sessionRepo) Touch(context.Context, session.Touch) error { return nil }
func (repo *sessionRepo) DeleteByIDHash(_ context.Context, hash []byte) error {
	delete(repo.values, string(hash))
	return nil
}
func (repo *sessionRepo) DeleteExpired(context.Context, time.Time) (int64, error) { return 0, nil }

type routeRepo struct{ routes map[string]Route }

func (repo *routeRepo) Create(_ context.Context, write RouteWrite) (Route, error) {
	for _, route := range repo.routes {
		if route.Slug == write.Slug {
			return Route{}, ErrConflict
		}
	}
	route := Route{ID: "22222222-2222-4222-8222-222222222222", Slug: write.Slug, DisplayName: write.DisplayName,
		UpstreamURL: write.UpstreamURL, UpstreamAuthMode: write.UpstreamAuthMode, SecretConfigured: write.UpstreamSecret != nil,
		Enabled: write.Enabled, RequestTimeout: write.RequestTimeout, Version: 1}
	repo.routes[route.ID] = route
	return route, nil
}
func (repo *routeRepo) Get(_ context.Context, id string) (Route, error) {
	route, ok := repo.routes[id]
	if !ok {
		return Route{}, routing.ErrRouteNotFound
	}
	return route, nil
}
func (repo *routeRepo) List(context.Context, RouteListQuery) (RoutePage, error) {
	return RoutePage{}, nil
}
func (repo *routeRepo) Update(context.Context, RouteWrite) (Route, error) {
	return repo.routes["11111111-1111-4111-8111-111111111111"], nil
}
func (repo *routeRepo) Delete(context.Context, string, int64) error { return nil }

type ruleRepo struct{}

func (ruleRepo) Create(context.Context, RewriteRuleWrite) (RewriteRule, error) {
	return RewriteRule{ID: "22222222-2222-4222-8222-222222222222", RouteID: "11111111-1111-4111-8111-111111111111", Name: "inject", Operations: []rewrite.RewriteOperation{}}, nil
}
func (ruleRepo) Get(context.Context, string, string) (RewriteRule, error) {
	return RewriteRule{ID: "22222222-2222-4222-8222-222222222222", RouteID: "11111111-1111-4111-8111-111111111111", Name: "inject", Operations: []rewrite.RewriteOperation{}}, nil
}
func (ruleRepo) ListByRouteID(context.Context, string) ([]RewriteRule, error) { return nil, nil }
func (ruleRepo) Update(context.Context, RewriteRuleWrite) (RewriteRule, error) {
	return RewriteRule{ID: "22222222-2222-4222-8222-222222222222", RouteID: "11111111-1111-4111-8111-111111111111", Name: "inject", Operations: []rewrite.RewriteOperation{}}, nil
}
func (ruleRepo) Delete(context.Context, string, string, int64) error { return nil }

type auditRepo struct{ page audit.Page }

func (auditRepo) Append(context.Context, audit.Event) (audit.Event, error) { return audit.Event{}, nil }
func (repo auditRepo) List(context.Context, audit.ListQuery) (audit.Page, error) {
	return repo.page, nil
}

type connection struct{}

func (connection) Test(context.Context, string) ConnectionResult {
	return ConnectionResult{PolicyAllowed: true}
}

type previewer struct{}

func (previewer) Preview(context.Context, PreviewRequest) (PreviewResult, error) {
	return PreviewResult{MatchedRules: []string{}, Before: json.RawMessage(`{}`), After: json.RawMessage(`{}`), Operations: []rewrite.RewriteOperation{}, UsedClaims: []string{}, Warnings: []string{}, Errors: []string{}}, nil
}

type policy struct{ err error }

func (value policy) ValidateURL(context.Context, *url.URL) error { return value.err }

var _ security.UpstreamPolicy = policy{}

type probe struct {
	calls  int
	result ConnectionResult
}

func (value *probe) Probe(context.Context, *url.URL) (ConnectionResult, error) {
	value.calls++
	return value.result, nil
}
