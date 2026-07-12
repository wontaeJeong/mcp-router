package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func TestForwarder_preservesMCPTransportAndReplacesSpoofedHeaders(t *testing.T) {
	// Given
	seen := make(chan *http.Request, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		seen <- request.Clone(request.Context())
		response.Header().Set("Mcp-Session-Id", request.Header.Get("Mcp-Session-Id"))
		response.WriteHeader(http.StatusAccepted)
	}))
	defer upstream.Close()
	forwarder := newTestForwarder(t, nil)
	request := httptest.NewRequest(http.MethodDelete, "/mcp/example?cursor=next", nil)
	request.Header.Set("Authorization", "Bearer client-token")
	request.Header.Set("X-MCP-Router-Subject", "attacker")
	request.Header.Set("Mcp-Session-Id", "session-1")
	request.Header.Set("MCP-Protocol-Version", "2025-03-26")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: upstream.URL + "/mcp?fixed=1", UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true}, RequestID: "request-1", Identity: identity.Identity{Subject: "subject-1", LoginID: "alice", Issuer: "issuer", Groups: []string{"ops", "bad\r\nvalue"}}})

	// Then
	if response.Code != http.StatusAccepted || response.Header().Get("Mcp-Session-Id") != "session-1" {
		t.Fatalf("response status=%d headers=%v body=%q", response.Code, response.Header(), response.Body.String())
	}
	select {
	case received := <-seen:
		if received.Method != http.MethodDelete || received.URL.Path != "/mcp" || received.URL.RawQuery != "fixed=1&cursor=next" {
			t.Fatalf("method/path/query = %s %s %s", received.Method, received.URL.Path, received.URL.RawQuery)
		}
		if received.Header.Get("Authorization") != "" || received.Header.Get("X-MCP-Router-Subject") != "subject-1" || received.Header.Get("MCP-Protocol-Version") != "2025-03-26" {
			t.Fatalf("upstream headers were not scrubbed and regenerated")
		}
		if received.Header.Get("X-MCP-Router-Groups") != `["ops"]` {
			t.Fatalf("groups = %q", received.Header.Get("X-MCP-Router-Groups"))
		}
	default:
		t.Fatal("upstream did not receive request")
	}
}

func TestForwarder_returnsPayloadTooLarge_when_rewriteBodyExceedsLimit(t *testing.T) {
	// Given
	forwarder := forwarder{
		policy: testPolicy{validate: func(context.Context, *url.URL) error { return nil }}, transport: &http.Transport{},
		rewriter: rewrite.NewEngine(ruleRepository{}), maxBodyBytes: 4,
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(`{"params":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: "http://upstream.example", UpstreamAuthMode: routing.UpstreamAuthNone}})

	// Then
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestForwarder_doesNotCallUpstream_when_rewrittenBodyExceedsLimit(t *testing.T) {
	// Given
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer upstream.Close()
	engine := rewrite.NewEngine(ruleRepository{rules: []rewrite.RewriteRule{{ID: "overflow", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"12345"`)}}}}}, rewrite.Config{MaxBodyBytes: 15})
	forwarder := newTestForwarder(t, engine)
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(`{"params":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{ID: "route-1", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone}})

	// Then
	if response.Code != http.StatusRequestEntityTooLarge || called {
		t.Fatalf("status=%d upstream-called=%t", response.Code, called)
	}
}

func TestForwarder_doesNotCallUpstream_when_replaceBodyIsNotAnObject(t *testing.T) {
	// Given
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer upstream.Close()
	engine := rewrite.NewEngine(ruleRepository{rules: []rewrite.RewriteRule{{ID: "invalid-root", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationReplaceBody, Value: json.RawMessage(`null`)}}}}})
	forwarder := newTestForwarder(t, engine)
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{ID: "route-1", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone}})

	// Then
	if response.Code != http.StatusBadRequest || called {
		t.Fatalf("status=%d upstream-called=%t", response.Code, called)
	}
}

func TestForwarder_doesNotCallUpstream_when_rewriteClaimIsMissing(t *testing.T) {
	// Given
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer upstream.Close()
	engine := rewrite.NewEngine(ruleRepository{rules: []rewrite.RewriteRule{{ID: "missing-claim", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/department", Value: json.RawMessage(`"${claims.department}"`)}}}}})
	forwarder := newTestForwarder(t, engine)
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{ID: "route-1", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone}, Identity: identity.Identity{Claims: map[string]any{}}})

	// Then
	if response.Code != http.StatusBadRequest || called {
		t.Fatalf("status=%d upstream-called=%t", response.Code, called)
	}
}

func TestForwarder_rewritesJSONPostAndRecalculatesContentLength(t *testing.T) {
	// Given
	var body map[string]any
	var contentLength int64
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		contentLength = request.ContentLength
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatalf("decode upstream request: %v", err)
		}
		response.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	engine := rewrite.NewEngine(ruleRepository{rules: []rewrite.RewriteRule{{ID: "add", Enabled: true, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/injected", Value: json.RawMessage(`true`)}}}}})
	forwarder := newTestForwarder(t, engine)
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(`{"params":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{ID: "route-1", UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true}})

	// Then
	if response.Code != http.StatusNoContent || body["params"].(map[string]any)["injected"] != true || contentLength != int64(len(`{"params":{"injected":true}}`)) {
		t.Fatalf("POST body was not rewritten with a matching content length")
	}
}

func TestForwarder_returnsGatewayTimeout_when_routeTimesOut(t *testing.T) {
	// Given
	upstream := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
	}))
	defer upstream.Close()
	forwarder := newTestForwarder(t, nil)
	request := httptest.NewRequest(http.MethodGet, "/mcp/example", nil)
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true, RequestTimeout: 20 * time.Millisecond}})

	// Then
	if response.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusGatewayTimeout)
	}
}

func newTestForwarder(t *testing.T, engine rewrite.Engine) Forwarder {
	t.Helper()
	return forwarder{
		policy: testPolicy{validate: func(context.Context, *url.URL) error { return nil }}, transport: &http.Transport{},
		rewriter: engine, maxBodyBytes: rewrite.DefaultMaxBodyBytes,
	}
}

type testPolicy struct {
	validate func(context.Context, *url.URL) error
}

func (policy testPolicy) ValidateURL(ctx context.Context, target *url.URL) error {
	return policy.validate(ctx, target)
}

type ruleRepository struct{ rules []rewrite.RewriteRule }

func (repository ruleRepository) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return repository.rules, nil
}
