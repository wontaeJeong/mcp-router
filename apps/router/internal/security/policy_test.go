package security

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"testing"
)

func TestPolicy_rejectsPrivateAndMetadataAddresses_when_privateModeEnabled(t *testing.T) {
	// Given
	resolver := staticResolver{answers: map[string][]netip.Addr{
		"private.test":          {netip.MustParseAddr("10.0.0.2")},
		"metadata.test":         {netip.MustParseAddr("169.254.169.254")},
		"alibaba-metadata.test": {netip.MustParseAddr("100.100.100.200")},
	}}
	policy := NewPolicy(Config{AllowPrivateUpstreams: true, Resolver: resolver})

	for _, rawURL := range []string{"http://metadata.test", "http://169.254.169.254", "http://alibaba-metadata.test"} {
		// When
		target, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("parse target: %v", err)
		}
		err = policy.ValidateURL(context.Background(), target)

		// Then
		if !errors.Is(err, ErrBlockedUpstream) {
			t.Fatalf("ValidateURL(%q) error = %v, want blocked", rawURL, err)
		}
	}
}

func TestPolicy_rejectsNonPublicSpecialPurposeAddresses_inProduction(t *testing.T) {
	// Given
	policy := NewPolicy(Config{Resolver: staticResolver{answers: map[string][]netip.Addr{
		"shared.test":        {netip.MustParseAddr("100.64.0.1")},
		"documentation.test": {netip.MustParseAddr("203.0.113.1")},
	}}})

	for _, rawURL := range []string{"http://shared.test", "http://documentation.test"} {
		// When
		target, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("parse target: %v", err)
		}
		err = policy.ValidateURL(context.Background(), target)

		// Then
		if !errors.Is(err, ErrBlockedUpstream) {
			t.Fatalf("ValidateURL(%q) error = %v, want blocked", rawURL, err)
		}
	}
}

func TestPolicy_allowsPrivateAddress_when_localPrivateModeEnabled(t *testing.T) {
	// Given
	policy := NewPolicy(Config{AllowPrivateUpstreams: true, Resolver: staticResolver{answers: map[string][]netip.Addr{
		"private.test": {netip.MustParseAddr("10.0.0.2")},
	}}})
	target, err := url.Parse("http://private.test")
	if err != nil {
		t.Fatalf("parse target: %v", err)
	}

	// When
	err = policy.ValidateURL(context.Background(), target)

	// Then
	if err != nil {
		t.Fatalf("ValidateURL() error = %v", err)
	}
}

func TestPolicy_rejectsPrivateAddress_when_productionModeEnabled(t *testing.T) {
	// Given
	policy := NewPolicy(Config{MaxRedirects: 1, Resolver: staticResolver{answers: map[string][]netip.Addr{
		"private.test": {netip.MustParseAddr("10.0.0.2")},
	}}})
	target, err := url.Parse("http://private.test")
	if err != nil {
		t.Fatalf("parse target: %v", err)
	}

	// When
	err = policy.ValidateURL(context.Background(), target)

	// Then
	if !errors.Is(err, ErrBlockedUpstream) {
		t.Fatalf("ValidateURL() error = %v, want blocked", err)
	}
}

func TestPolicy_rejectsInvalidURLShapes(t *testing.T) {
	// Given
	policy := NewPolicy(Config{})

	for _, rawURL := range []string{"ftp://example.com", "http://user@example.com", "http://example.com/#fragment"} {
		// When
		target, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("parse target: %v", err)
		}
		err = policy.ValidateURL(context.Background(), target)

		// Then
		if !errors.Is(err, ErrInvalidUpstream) {
			t.Fatalf("ValidateURL(%q) error = %v, want invalid", rawURL, err)
		}
	}
}

func TestPolicy_revalidatesRedirectTarget(t *testing.T) {
	// Given
	policy := NewPolicy(Config{MaxRedirects: 1, Resolver: staticResolver{answers: map[string][]netip.Addr{
		"safe.test":    {netip.MustParseAddr("203.0.113.1")},
		"private.test": {netip.MustParseAddr("10.0.0.2")},
	}}})
	request, err := httpRequest("http://private.test")
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	// When
	err = policy.CheckRedirect(request, nil)

	// Then
	if !errors.Is(err, ErrBlockedUpstream) {
		t.Fatalf("CheckRedirect() error = %v, want blocked", err)
	}
}

func TestPolicy_allowsConfiguredRedirectCount(t *testing.T) {
	// Given
	policy := NewPolicy(Config{MaxRedirects: 1, Resolver: staticResolver{answers: map[string][]netip.Addr{
		"safe.test": {netip.MustParseAddr("8.8.8.8")},
	}}})
	request, err := httpRequest("http://safe.test/next")
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	previous, err := httpRequest("http://safe.test/start")
	if err != nil {
		t.Fatalf("new previous request: %v", err)
	}

	// When
	err = policy.CheckRedirect(request, []*http.Request{previous})

	// Then
	if err != nil {
		t.Fatalf("CheckRedirect() error = %v", err)
	}
}

func TestPolicy_revalidatesDNSAnswersAtDialTime(t *testing.T) {
	// Given
	resolver := &rotatingResolver{answers: [][]netip.Addr{
		{netip.MustParseAddr("8.8.8.8")},
		{netip.MustParseAddr("127.0.0.1")},
	}}
	policy := NewPolicy(Config{Resolver: resolver})
	target, err := url.Parse("http://rebind.test:80")
	if err != nil {
		t.Fatalf("parse target: %v", err)
	}
	if err := policy.ValidateURL(context.Background(), target); err != nil {
		t.Fatalf("initial validation: %v", err)
	}

	// When
	_, err = policy.dialContext(context.Background(), "tcp", "rebind.test:80")

	// Then
	if !errors.Is(err, ErrBlockedUpstream) {
		t.Fatalf("dialContext() error = %v, want blocked", err)
	}
}

type staticResolver struct{ answers map[string][]netip.Addr }

func (resolver staticResolver) LookupNetIP(_ context.Context, _ string, host string) ([]netip.Addr, error) {
	answers, ok := resolver.answers[host]
	if !ok {
		return nil, errors.New("host not found")
	}
	return answers, nil
}

type rotatingResolver struct {
	answers [][]netip.Addr
	index   int
}

func (resolver *rotatingResolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	if resolver.index >= len(resolver.answers) {
		return nil, net.ErrClosed
	}
	answer := resolver.answers[resolver.index]
	resolver.index++
	return answer, nil
}

func httpRequest(rawURL string) (*http.Request, error) {
	return http.NewRequestWithContext(context.Background(), http.MethodGet, rawURL, nil)
}
