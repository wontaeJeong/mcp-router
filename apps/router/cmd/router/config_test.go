package main

import (
	"bytes"
	"encoding/base64"
	"net/netip"
	"testing"
)

func TestLoadRuntimeConfig_rejectsLocalOnlySettingsWithoutLocalProfile(t *testing.T) {
	// Given
	environment := map[string]string{
		"DATABASE_URL":             "postgres://router:test@db/router",
		"MCP_ROUTER_SECRET_KEY":    "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"ALLOW_PRIVATE_UPSTREAMS":  "true",
		"ADMIN_COOKIE_SECURE":      "false",
		"MCP_ROUTER_LOCAL_PROFILE": "false",
	}

	// When
	_, err := loadRuntimeConfig(func(name string) string { return environment[name] })

	// Then
	if err == nil {
		t.Fatal("expected local-only settings to be rejected")
	}
}

func TestLoadRuntimeConfig_allowsLocalOnlySettingsInLocalProfile(t *testing.T) {
	// Given
	environment := map[string]string{
		"DATABASE_URL":             "postgres://router:test@db/router",
		"MCP_ROUTER_SECRET_KEY":    "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"ALLOW_PRIVATE_UPSTREAMS":  "true",
		"ADMIN_COOKIE_SECURE":      "false",
		"MCP_ROUTER_LOCAL_PROFILE": "true",
	}

	// When
	config, err := loadRuntimeConfig(func(name string) string { return environment[name] })

	// Then
	if err != nil {
		t.Fatalf("load local config: %v", err)
	}
	if !config.Policy.AllowPrivateUpstreams || !config.LocalCookies {
		t.Fatalf("expected local policy and cookies, got %+v", config)
	}
}

func TestLoadRuntimeConfig_rejectsKnownDevelopmentSecretKeyOutsideLocalProfile(t *testing.T) {
	// Given
	environment := map[string]string{
		"DATABASE_URL":          "postgres://router:test@db/router",
		"MCP_ROUTER_SECRET_KEY": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
	}

	// When
	_, err := loadRuntimeConfig(func(name string) string { return environment[name] })

	// Then
	if err == nil {
		t.Fatal("expected known development secret key to be rejected")
	}
}

func TestLoadRuntimeConfig_keepsTrustedProxyCIDRsSeparateFromMCPPrivateUpstreams(t *testing.T) {
	// Given
	environment := map[string]string{
		"DATABASE_URL":                   "postgres://router:test@db/router",
		"MCP_ROUTER_SECRET_KEY":          base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)),
		"MCP_ROUTER_TRUSTED_PROXY_CIDRS": "10.0.0.0/8",
	}

	// When
	config, err := loadRuntimeConfig(func(name string) string { return environment[name] })

	// Then
	if err != nil {
		t.Fatalf("load production config: %v", err)
	}
	if config.Policy.AllowPrivateUpstreams {
		t.Fatal("trusted proxy CIDRs enabled private MCP upstreams")
	}
	want := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	if len(config.TrustedProxyCIDRs) != 1 || config.TrustedProxyCIDRs[0] != want[0] {
		t.Fatalf("trusted proxy CIDRs = %v, want %v", config.TrustedProxyCIDRs, want)
	}
}
