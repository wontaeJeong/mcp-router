package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var (
	ErrInvalidUpstream     = errors.New("invalid upstream URL")
	ErrBlockedUpstream     = errors.New("blocked upstream address")
	ErrRedirectBlocked     = errors.New("redirect blocked")
	specialPurposePrefixes = []netip.Prefix{
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("198.18.0.0/15"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
		netip.MustParsePrefix("240.0.0.0/4"),
		netip.MustParsePrefix("64:ff9b::/96"),
		netip.MustParsePrefix("64:ff9b:1::/48"),
		netip.MustParsePrefix("100::/64"),
		netip.MustParsePrefix("2001::/23"),
		netip.MustParsePrefix("2001:db8::/32"),
	}
)

type Resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

type Config struct {
	AllowPrivateUpstreams bool
	AllowedHosts          []string
	AllowedCIDRs          []netip.Prefix
	Resolver              Resolver
	MaxRedirects          int
}

type Policy struct {
	allowPrivate bool
	allowedHosts []string
	allowedCIDRs []netip.Prefix
	resolver     Resolver
	maxRedirects int
}

func NewPolicy(config Config) *Policy {
	resolver := config.Resolver
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	return &Policy{
		allowPrivate: config.AllowPrivateUpstreams,
		allowedHosts: append([]string(nil), config.AllowedHosts...),
		allowedCIDRs: append([]netip.Prefix(nil), config.AllowedCIDRs...),
		resolver:     resolver, maxRedirects: config.MaxRedirects,
	}
}

func (policy *Policy) ValidateURL(ctx context.Context, target *url.URL) error {
	if target == nil || (target.Scheme != "http" && target.Scheme != "https") || target.User != nil || target.Fragment != "" || target.Hostname() == "" {
		return ErrInvalidUpstream
	}
	if !policy.hostAllowed(target.Hostname()) {
		return ErrBlockedUpstream
	}
	addresses, err := policy.resolve(ctx, target.Hostname())
	if err != nil {
		return fmt.Errorf("resolve upstream: %w", err)
	}
	for _, address := range addresses {
		if !policy.addressAllowed(address) {
			return ErrBlockedUpstream
		}
	}
	return nil
}

func (policy *Policy) Transport() *http.Transport {
	return &http.Transport{
		Proxy:             nil,
		DialContext:       policy.dialContext,
		ForceAttemptHTTP2: true,
		MaxIdleConns:      100, MaxIdleConnsPerHost: 10, IdleConnTimeout: 90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}

func (policy *Policy) HTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: policy.Transport(), Timeout: timeout, CheckRedirect: policy.CheckRedirect}
}

func (policy *Policy) CheckRedirect(request *http.Request, previous []*http.Request) error {
	if policy.maxRedirects <= 0 || len(previous) > policy.maxRedirects {
		return ErrRedirectBlocked
	}
	if err := policy.ValidateURL(request.Context(), request.URL); err != nil {
		return err
	}
	return nil
}

func (policy *Policy) dialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("split upstream address: %w", err)
	}
	addresses, err := policy.resolve(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolve upstream before dial: %w", err)
	}
	dialer := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	for _, candidate := range addresses {
		if !policy.addressAllowed(candidate) {
			return nil, ErrBlockedUpstream
		}
		connection, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(candidate.String(), port))
		if dialErr == nil {
			return connection, nil
		}
		err = dialErr
	}
	return nil, fmt.Errorf("dial upstream: %w", err)
}

func (policy *Policy) resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if address, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{address.Unmap()}, nil
	}
	addresses, err := policy.resolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("lookup %q: %w", host, err)
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("lookup %q: %w", host, ErrBlockedUpstream)
	}
	return addresses, nil
}

func (policy *Policy) hostAllowed(host string) bool {
	if len(policy.allowedHosts) == 0 {
		return true
	}
	for _, allowed := range policy.allowedHosts {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return true
		}
	}
	return false
}

func (policy *Policy) addressAllowed(address netip.Addr) bool {
	address = address.Unmap()
	if address.IsUnspecified() || address.IsLoopback() || address.IsLinkLocalUnicast() || address.IsLinkLocalMulticast() || address.IsMulticast() || isMetadata(address) {
		return false
	}
	if address.IsPrivate() {
		if !policy.allowPrivate {
			return false
		}
	} else if isSpecialPurpose(address) {
		return false
	}
	if len(policy.allowedCIDRs) == 0 {
		return true
	}
	for _, prefix := range policy.allowedCIDRs {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

func isMetadata(address netip.Addr) bool {
	return address == netip.MustParseAddr("169.254.169.254") || address == netip.MustParseAddr("100.100.100.200") || address == netip.MustParseAddr("fd00:ec2::254")
}

func isSpecialPurpose(address netip.Addr) bool {
	for _, prefix := range specialPurposePrefixes {
		if prefix.Contains(address) {
			return true
		}
	}
	return !address.IsGlobalUnicast()
}
