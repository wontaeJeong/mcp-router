package main

import "testing"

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
