package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test_healthz_returns_ok(t *testing.T) {
	// Given
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	// When
	newHandler().ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if response.Body.String() != "ok\n" {
		t.Fatalf("expected health response, got %q", response.Body.String())
	}
}

func Test_oauth_discovery_is_not_exposed(t *testing.T) {
	// Given
	request := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil)
	response := httptest.NewRecorder()

	// When
	newHandler().ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func Test_admin_login_is_reserved_for_integration(t *testing.T) {
	// Given
	request := httptest.NewRequest(http.MethodGet, "/admin/login", nil)
	response := httptest.NewRecorder()

	// When
	newHandler().ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusNotImplemented {
		t.Fatalf("expected status %d, got %d", http.StatusNotImplemented, response.Code)
	}
}
