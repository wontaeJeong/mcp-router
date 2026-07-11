package authn

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"mcp-router/apps/router/internal/identity"
)

func TestMiddleware_removes_spoofed_headers_and_authorization(t *testing.T) {
	// Given
	validator := validatorFunc(func(context.Context, string) (*identity.Identity, error) {
		return &identity.Identity{Subject: "subject-1", LoginID: "alice"}, nil
	})
	next := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		principal, ok := identity.FromContext(request.Context())
		if !ok || principal.Subject != "subject-1" {
			t.Error("trusted identity missing from context")
		}
		if RequestID(request.Context()) == "" {
			t.Error("request ID missing from context")
		}
		if request.Header.Get("Authorization") != "" {
			t.Error("authorization reached downstream")
		}
		for _, name := range request.Header.Values("X-MCP-Router-Subject") {
			if name != "" {
				t.Errorf("spoofed header reached downstream: %q", name)
			}
		}
		if request.Header.Get("X-MCP-Router-Other") != "" {
			t.Error("router-prefixed spoofed header reached downstream")
		}
		response.WriteHeader(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodGet, "/mcp/example", nil)
	request.Header.Set("Authorization", "Bearer token")
	request.Header.Set("X-MCP-Router-Subject", "attacker")
	request.Header.Set("X-MCP-Router-Other", "attacker")
	response := httptest.NewRecorder()

	// When
	Middleware(validator)(next).ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d", http.StatusNoContent, response.Code)
	}
}

func TestMiddleware_returns_contract_unauthorized_response(t *testing.T) {
	// Given
	validator := validatorFunc(func(context.Context, string) (*identity.Identity, error) {
		return nil, errors.New("invalid token")
	})
	request := httptest.NewRequest(http.MethodGet, "/mcp/example", nil)
	request.Header.Set("Authorization", "Bearer token")
	response := httptest.NewRecorder()

	// When
	Middleware(validator)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream handler should not run")
	})).ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d, got %d", http.StatusUnauthorized, response.Code)
	}
	if got := response.Header().Get("WWW-Authenticate"); got != `Bearer realm="mcp-router"` {
		t.Fatalf("unexpected WWW-Authenticate header: %q", got)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("unexpected content type: %q", got)
	}
	if got := response.Header().Get("resource_metadata"); got != "" {
		t.Fatalf("unexpected resource metadata header: %q", got)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error != "unauthorized" {
		t.Fatalf("unexpected error body: %q", body.Error)
	}
}

type validatorFunc func(context.Context, string) (*identity.Identity, error)

func (fn validatorFunc) Validate(ctx context.Context, rawToken string) (*identity.Identity, error) {
	return fn(ctx, rawToken)
}
