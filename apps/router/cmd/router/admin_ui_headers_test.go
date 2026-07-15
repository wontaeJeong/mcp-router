package main

import (
	"net/http"
	"testing"
)

func TestSanitizeAdminUIHeaders_removesBrowserCredentialsAndRouterIdentityNamespace(t *testing.T) {
	// Given
	headers := http.Header{"Authorization": []string{"Bearer browser-token"}, "Cookie": []string{"admin=session"},
		"X-Mcp-Router-Subject": []string{"spoofed"}, "X-Mcp-Router-Custom": []string{"spoofed"}, "Accept": []string{"text/html"}}

	// When
	sanitizeAdminUIHeaders(headers)

	// Then
	if headers.Get("Authorization") != "" || headers.Get("Cookie") != "" || headers.Get("X-MCP-Router-Subject") != "" || headers.Get("X-MCP-Router-Custom") != "" {
		t.Fatalf("expected browser credentials and Router identity namespace to be removed, got %v", headers)
	}
	if headers.Get("Accept") != "text/html" {
		t.Fatalf("expected non-sensitive header to be preserved, got %v", headers)
	}
}
