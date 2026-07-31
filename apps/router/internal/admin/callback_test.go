package admin

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestCallbackMatches_honorsForwardedHTTPSFromTrustedProxy(t *testing.T) {
	// Given
	request := httptest.NewRequest(http.MethodGet, "http://router.test/admin/oidc/callback", nil)
	request.RemoteAddr = "10.0.0.12:4321"
	request.Header.Set("X-Forwarded-Proto", "https")

	// When
	matches := callbackMatches(request, "https://router.test/admin/oidc/callback", []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")})

	// Then
	if !matches {
		t.Fatal("expected trusted proxy forwarded HTTPS callback to match")
	}
}

func TestCallbackMatches_ignoresForwardedHTTPSFromUntrustedClient(t *testing.T) {
	// Given
	request := httptest.NewRequest(http.MethodGet, "http://router.test/admin/oidc/callback", nil)
	request.RemoteAddr = "198.51.100.12:4321"
	request.Header.Set("X-Forwarded-Proto", "https")

	// When
	matches := callbackMatches(request, "https://router.test/admin/oidc/callback", []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")})

	// Then
	if matches {
		t.Fatal("expected untrusted forwarded HTTPS callback to be rejected")
	}
}

func TestCallbackMatches_rejectsMalformedForwardedSchemeFromTrustedProxy(t *testing.T) {
	for _, forwarded := range []string{"HTTPS", "https,http", "ftp"} {
		t.Run(forwarded, func(t *testing.T) {
			// Given
			request := httptest.NewRequest(http.MethodGet, "http://router.test/admin/oidc/callback", nil)
			request.RemoteAddr = "10.0.0.12:4321"
			request.Header.Set("X-Forwarded-Proto", forwarded)

			// When
			matches := callbackMatches(request, "https://router.test/admin/oidc/callback", []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")})

			// Then
			if matches {
				t.Fatalf("forwarded scheme %q matched", forwarded)
			}
		})
	}
}
