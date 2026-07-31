package proxy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func TestForwarder_returnsBadGateway_when_rewriteRepositoryFails(t *testing.T) {
	// Given
	engine := rewrite.NewEngine(failingRuleRepository{})
	forwarder := newTestForwarder(t, engine)
	request := httptest.NewRequest(http.MethodPost, "/mcp/example", strings.NewReader(`{"params":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{ID: "route-1", UpstreamURL: "http://upstream.example", UpstreamAuthMode: routing.UpstreamAuthNone}})

	// Then
	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
}

func TestForwarder_returnsBadGateway_when_upstreamURLIsMalformed(t *testing.T) {
	// Given
	forwarder := newTestForwarder(t, nil)
	request := httptest.NewRequest(http.MethodGet, "/example/mcp", nil)
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: "http://[::1", UpstreamAuthMode: routing.UpstreamAuthNone}})

	// Then
	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
}

type failingRuleRepository struct{}

func (failingRuleRepository) ListEnabledByRouteID(context.Context, string) ([]rewrite.RewriteRule, error) {
	return nil, errors.New("store unavailable")
}
