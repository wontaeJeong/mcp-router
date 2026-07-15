package main

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/security"
)

type runtimeConfig struct {
	Address           string
	DatabaseURL       string
	SecretKey         string
	AdminWebURL       string
	MaxBodyBytes      int64
	Policy            security.Config
	TrustedProxyCIDRs []netip.Prefix
	LocalCookies      bool
}

var knownDevelopmentSecretKey = [32]byte{}

func loadRuntimeConfig(getenv func(string) string) (runtimeConfig, error) {
	allowPrivate, err := optionalBool(getenv("ALLOW_PRIVATE_UPSTREAMS"), false)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("parse ALLOW_PRIVATE_UPSTREAMS: %w", err)
	}
	adminCookieSecure, err := optionalBool(getenv("ADMIN_COOKIE_SECURE"), true)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("parse ADMIN_COOKIE_SECURE: %w", err)
	}
	localProfile, err := optionalBool(getenv("MCP_ROUTER_LOCAL_PROFILE"), false)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("parse MCP_ROUTER_LOCAL_PROFILE: %w", err)
	}
	if (allowPrivate || !adminCookieSecure) && !localProfile {
		return runtimeConfig{}, fmt.Errorf("ALLOW_PRIVATE_UPSTREAMS and ADMIN_COOKIE_SECURE=false require MCP_ROUTER_LOCAL_PROFILE=true")
	}
	maxBodyBytes, err := optionalPositiveInt64(getenv("MCP_ROUTER_MAX_BODY_BYTES"), rewrite.DefaultMaxBodyBytes)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("parse MCP_ROUTER_MAX_BODY_BYTES: %w", err)
	}
	maxRedirects, err := optionalNonnegativeInt(getenv("MCP_ROUTER_MAX_REDIRECTS"), 0)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("parse MCP_ROUTER_MAX_REDIRECTS: %w", err)
	}
	allowedCIDRs, err := parseCIDRs("MCP_ROUTER_ALLOWED_CIDRS", getenv("MCP_ROUTER_ALLOWED_CIDRS"))
	if err != nil {
		return runtimeConfig{}, err
	}
	trustedProxyCIDRs, err := parseCIDRs("MCP_ROUTER_TRUSTED_PROXY_CIDRS", getenv("MCP_ROUTER_TRUSTED_PROXY_CIDRS"))
	if err != nil {
		return runtimeConfig{}, err
	}
	address := getenv("MCP_ROUTER_LISTEN_ADDR")
	if address == "" {
		address = ":8080"
	}
	if getenv("DATABASE_URL") == "" || getenv("MCP_ROUTER_SECRET_KEY") == "" {
		return runtimeConfig{}, fmt.Errorf("DATABASE_URL and MCP_ROUTER_SECRET_KEY are required")
	}
	if !localProfile && isKnownDevelopmentSecretKey(getenv("MCP_ROUTER_SECRET_KEY")) {
		return runtimeConfig{}, fmt.Errorf("MCP_ROUTER_SECRET_KEY is a known development key")
	}
	adminWebURL := getenv("MCP_ROUTER_ADMIN_WEB_URL")
	if adminWebURL == "" {
		adminWebURL = "http://admin-web:8080"
	}
	return runtimeConfig{Address: address, DatabaseURL: getenv("DATABASE_URL"), SecretKey: getenv("MCP_ROUTER_SECRET_KEY"), AdminWebURL: adminWebURL,
		MaxBodyBytes: maxBodyBytes, TrustedProxyCIDRs: trustedProxyCIDRs, LocalCookies: !adminCookieSecure, Policy: security.Config{AllowPrivateUpstreams: allowPrivate,
			AllowedHosts: splitCSV(getenv("MCP_ROUTER_ALLOWED_HOSTS")), AllowedCIDRs: allowedCIDRs, MaxRedirects: maxRedirects}}, nil
}

func isKnownDevelopmentSecretKey(encoded string) bool {
	key, err := base64.StdEncoding.DecodeString(encoded)
	return err == nil && subtle.ConstantTimeCompare(key, knownDevelopmentSecretKey[:]) == 1
}

func optionalBool(value string, fallback bool) (bool, error) {
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseBool(value)
}

func optionalPositiveInt64(value string, fallback int64) (int64, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("must be a positive integer")
	}
	return parsed, nil
}

func optionalNonnegativeInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("must be a non-negative integer")
	}
	return parsed, nil
}

func parseCIDRs(name string, value string) ([]netip.Prefix, error) {
	values := splitCSV(value)
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			values = append(values, part)
		}
	}
	return values
}
