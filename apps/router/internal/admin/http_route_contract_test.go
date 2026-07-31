package admin

import (
	"net/http"
	"strings"
	"testing"
)

func TestHTTPHandler_create_route_accepts_one_character_name_and_typed_secret(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	body := `{"mcpName":"a","displayName":"A","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_bearer","upstreamSecret":{"bearerToken":"top-secret"},"enabled":true,"requestTimeoutMs":1000,"version":0}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", body, cookie, csrf)

	// Then
	if response.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "top-secret") || jsonContains(response.Body.Bytes(), "upstreamSecret") {
		t.Fatal("route response exposed write-only secret")
	}
}

func TestHTTPHandler_create_route_accepts_header_envelope_without_exposing_secret(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	body := `{"mcpName":"headers","displayName":"Headers","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_headers","upstreamSecret":{"headers":{"X-API-Key":"top-secret"}},"enabled":true,"requestTimeoutMs":1000,"version":0}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", body, cookie, csrf)

	// Then
	if response.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "top-secret") || jsonContains(response.Body.Bytes(), "upstreamSecret") {
		t.Fatal("route response exposed write-only header secret")
	}
}

func TestHTTPHandler_create_route_rejects_reserved_name_as_invalid_configuration(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	body := `{"mcpName":"admin","displayName":"Admin","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"none","enabled":true,"requestTimeoutMs":1000,"version":0}`

	// When
	response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", body, cookie, csrf)

	// Then
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("create status = %d, want 422: %s", response.Code, response.Body.String())
	}
}

func TestHTTPHandler_create_route_rejects_untyped_secret_as_bad_request(t *testing.T) {
	// Given
	handler, _ := newHTTPHandler(t, fakeOIDC{})
	cookie, csrf := loginCookie(t, handler)
	tests := []struct {
		name string
		body string
	}{
		{name: "bare bearer string", body: `{"mcpName":"weather","displayName":"Weather","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_bearer","upstreamSecret":"legacy-secret","enabled":true,"requestTimeoutMs":1000,"version":0}`},
		{name: "bare headers map", body: `{"mcpName":"weather","displayName":"Weather","description":"","upstreamUrl":"https://example.test/mcp","upstreamAuthMode":"static_headers","upstreamSecret":{"X-API-Key":"legacy-secret"},"enabled":true,"requestTimeoutMs":1000,"version":0}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			response := serveAdmin(t, handler, http.MethodPost, "/api/v1/mcps", test.body, cookie, csrf)

			// Then
			if response.Code != http.StatusBadRequest {
				t.Fatalf("create status = %d, want 400: %s", response.Code, response.Body.String())
			}
		})
	}
}
