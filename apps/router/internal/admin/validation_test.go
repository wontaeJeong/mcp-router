package admin

import (
	"encoding/json"
	"testing"
	"time"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func TestValidateRuleWrite_rejects_protected_or_malformed_paths(t *testing.T) {
	// Given
	base := RewriteRuleWrite{Name: "inject", Version: 0, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/arguments/name", Value: json.RawMessage(`"value"`)}}}

	// When
	protected := base
	protected.Operations[0].Path = "/method"
	malformed := base
	malformed.Operations[0].Path = "/params/~x"

	// Then
	if validateRuleWrite(protected) == nil {
		t.Fatal("protected path was accepted")
	}
	if validateRuleWrite(malformed) == nil {
		t.Fatal("malformed JSON Pointer was accepted")
	}
}

func TestValidateRouteWrite_rejects_secret_exposure_url_shapes(t *testing.T) {
	// Given
	write := RouteWrite{Slug: "weather", DisplayName: "Weather", UpstreamURL: "https://user:password@example.test/#fragment", UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true, RequestTimeout: time.Second}

	// When
	err := validateRouteWrite(write, true)

	// Then
	if err == nil {
		t.Fatal("URL with userinfo and fragment was accepted")
	}
}

func TestValidMCPName_rejects_reserved_names_and_accepts_one_character_name(t *testing.T) {
	// Given
	reserved := []string{"admin", "api", "healthz", "readyz", "metrics", "debug", "static", "assets", "v1", ".well-known"}

	// When / Then
	for _, value := range reserved {
		if validMCPName(value) {
			t.Fatalf("reserved MCP name %q was accepted", value)
		}
	}
	if !validMCPName("m") {
		t.Fatal("one-character MCP name was rejected")
	}
}

func TestNormalizeRouteUpdate_clears_or_requires_compatible_secret(t *testing.T) {
	// Given
	previous := Route{UpstreamAuthMode: routing.UpstreamAuthStaticBearer, SecretConfigured: true}
	toNone := RouteWrite{UpstreamAuthMode: routing.UpstreamAuthNone}
	toHeaders := RouteWrite{UpstreamAuthMode: routing.UpstreamAuthStaticHeaders}

	// When
	cleared, clearErr := normalizeRouteUpdate(toNone, previous)
	_, incompatibleErr := normalizeRouteUpdate(toHeaders, previous)

	// Then
	if clearErr != nil || !cleared.RemoveUpstreamSecret {
		t.Fatalf("none transition = %#v, err=%v", cleared, clearErr)
	}
	if incompatibleErr == nil {
		t.Fatal("secret-bearing mode transition without replacement was accepted")
	}
}
