package main

import (
	"net/http"
	"testing"
)

func TestSanitizeAdminUIHeaders_removesBrowserCredentials(t *testing.T) {
	// Given
	headers := http.Header{"Authorization": []string{"Bearer browser-token"}, "Cookie": []string{"admin=session"}, "Accept": []string{"text/html"}}

	// When
	sanitizeAdminUIHeaders(headers)

	// Then
	if headers.Get("Authorization") != "" || headers.Get("Cookie") != "" {
		t.Fatalf("expected browser credentials to be removed, got %v", headers)
	}
	if headers.Get("Accept") != "text/html" {
		t.Fatalf("expected non-sensitive header to be preserved, got %v", headers)
	}
}
