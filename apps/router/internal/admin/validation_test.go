package admin

import (
	"encoding/json"
	"testing"
	"time"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func TestValidateRuleWrite_rejects_malformed_paths(t *testing.T) {
	// Given
	base := RewriteRuleWrite{Name: "inject", Version: 0, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/arguments/name", Value: json.RawMessage(`"value"`)}}}

	// When
	malformed := base
	malformed.Operations[0].Path = "/params/~x"

	// Then
	if validateRuleWrite(malformed, NewRewriteContext(nil, nil, false)) == nil {
		t.Fatal("malformed JSON Pointer was accepted")
	}
}

func TestValidateRuleWrite_rejects_unallowlisted_claim_template(t *testing.T) {
	// Given
	write := RewriteRuleWrite{Name: "denied", Version: 0, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"${claims.session_state}"`)}}}

	// When
	err := validateRuleWrite(write, NewRewriteContext([]string{"department"}, []string{"session_state"}, false))

	// Then
	if err == nil {
		t.Fatal("denied custom claim template was accepted")
	}
}

func TestValidateRuleWrite_allows_local_allow_all_templates_except_denied_paths(t *testing.T) {
	// Given
	allowed := RewriteRuleWrite{Name: "local claim", Version: 0, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"${claims.department}"`)}}}
	denied := RewriteRuleWrite{Name: "denied claim", Version: 0, Operations: []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"${claims.session_state}"`)}}}
	context := NewRewriteContext(nil, []string{"session_state"}, true)

	// When
	allowedErr := validateRuleWrite(allowed, context)
	deniedErr := validateRuleWrite(denied, context)

	// Then
	if allowedErr != nil || deniedErr == nil {
		t.Fatalf("allowed error=%v denied error=%v", allowedErr, deniedErr)
	}
}

func TestValidateRuleWrite_accepts_shared_full_pointer_operations(t *testing.T) {
	// Given
	write := RewriteRuleWrite{Name: "rewrite envelope", Version: 0, Operations: []rewrite.RewriteOperation{
		{Op: rewrite.OperationSet, Path: "/method", Value: json.RawMessage(`"${claims.department}"`)},
		{Op: rewrite.OperationSet, Path: "/params/loginid", Value: json.RawMessage(`"${identity.loginid}"`)},
	}}

	// When
	err := validateRuleWrite(write, NewRewriteContext([]string{"department"}, nil, false))

	// Then
	if err != nil {
		t.Fatalf("validate rule write: %v", err)
	}
}

func TestValidateRuleWrite_rejects_shared_operation_conflicts(t *testing.T) {
	// Given
	tests := []struct {
		name       string
		operations []rewrite.RewriteOperation
	}{
		{name: "set then replace body", operations: []rewrite.RewriteOperation{
			{Op: rewrite.OperationSet, Path: "/method", Value: json.RawMessage(`"tools/list"`)},
			{Op: rewrite.OperationReplaceBody, Path: "", Value: json.RawMessage(`{"jsonrpc":"2.0"}`)},
		}},
		{name: "replace body then set", operations: []rewrite.RewriteOperation{
			{Op: rewrite.OperationReplaceBody, Path: "", Value: json.RawMessage(`{"jsonrpc":"2.0"}`)},
			{Op: rewrite.OperationSet, Path: "/method", Value: json.RawMessage(`"tools/list"`)},
		}},
		{name: "delete ancestor then set descendant", operations: []rewrite.RewriteOperation{
			{Op: rewrite.OperationDelete, Path: "/params"},
			{Op: rewrite.OperationSet, Path: "/params/name", Value: json.RawMessage(`"weather"`)},
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			err := validateRuleWrite(RewriteRuleWrite{Name: "invalid", Operations: test.operations}, NewRewriteContext(nil, nil, false))

			// Then
			if err == nil {
				t.Fatal("conflicting operations were accepted")
			}
		})
	}
}

func TestValidateRuleWrite_rejects_shared_invalid_templates_pointers_and_replacements(t *testing.T) {
	// Given
	tests := []struct {
		name      string
		operation rewrite.RewriteOperation
	}{
		{name: "unknown template", operation: rewrite.RewriteOperation{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"${identity.unknown}"`)}},
		{name: "malformed pointer", operation: rewrite.RewriteOperation{Op: rewrite.OperationSet, Path: "/params/~x", Value: json.RawMessage(`"value"`)}},
		{name: "replacement path", operation: rewrite.RewriteOperation{Op: rewrite.OperationReplaceBody, Path: "/params", Value: json.RawMessage(`{}`)}},
		{name: "missing replacement", operation: rewrite.RewriteOperation{Op: rewrite.OperationReplaceBody, Path: ""}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			err := validateRuleWrite(RewriteRuleWrite{Name: "invalid", Version: 0, Operations: []rewrite.RewriteOperation{test.operation}}, NewRewriteContext(nil, nil, false))

			// Then
			if err == nil {
				t.Fatal("invalid shared rewrite operation was accepted")
			}
		})
	}
}

func TestValidateRuleWrite_enforces_name_and_priority_boundaries(t *testing.T) {
	validOperation := rewrite.RewriteOperation{Op: rewrite.OperationSet, Path: "/params/value", Value: json.RawMessage(`"ok"`)}
	tests := []struct {
		name     string
		ruleName string
		priority int
		valid    bool
	}{
		{name: "priority zero", ruleName: "zero", priority: 0, valid: true},
		{name: "priority maximum", ruleName: "maximum", priority: 1_000_000, valid: true},
		{name: "negative priority", ruleName: "negative", priority: -1},
		{name: "priority above maximum", ruleName: "large", priority: 1_000_001},
		{name: "empty name", ruleName: ""},
		{name: "whitespace name", ruleName: "  "},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateRuleWrite(RewriteRuleWrite{Name: test.ruleName, Priority: test.priority, Operations: []rewrite.RewriteOperation{validOperation}}, NewRewriteContext(nil, nil, false))
			if (err == nil) != test.valid {
				t.Fatalf("error = %v, valid = %t", err, test.valid)
			}
		})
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

func TestValidateRouteWrite_accepts_routable_one_character_name(t *testing.T) {
	// Given
	write := validRouteWrite()
	write.Slug = "a"

	// When
	err := validateRouteWrite(write, true)

	// Then
	if err != nil {
		t.Fatalf("one-character MCP name rejected: %v", err)
	}
}

func TestValidateRouteWrite_rejects_reserved_and_invalid_names(t *testing.T) {
	// Given
	invalidNames := []string{"admin", "api", "healthz", "readyz", "metrics", "debug", "static", "assets", "v1", ".well-known", "Upper", "a_"}

	for _, name := range invalidNames {
		t.Run(name, func(t *testing.T) {
			write := validRouteWrite()
			write.Slug = name

			// When
			err := validateRouteWrite(write, true)

			// Then
			if err == nil {
				t.Fatalf("unroutable MCP name %q was accepted", name)
			}
		})
	}
}

func TestValidateRouteWrite_accepts_runtime_credential_envelopes(t *testing.T) {
	// Given
	token := "route-token"
	tests := []struct {
		name   string
		mode   routing.UpstreamAuthMode
		secret *UpstreamSecret
	}{
		{name: "bearer", mode: routing.UpstreamAuthStaticBearer, secret: &UpstreamSecret{BearerToken: &token}},
		{name: "headers", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{Headers: map[string]string{"X-API-Key": "route-key"}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			write := validRouteWrite()
			write.UpstreamAuthMode = test.mode
			write.UpstreamSecret = test.secret

			// When
			err := validateRouteWrite(write, true)

			// Then
			if err != nil {
				t.Fatalf("runtime-compatible secret rejected: %v", err)
			}
		})
	}
}

func TestValidateRouteWrite_rejects_mode_mismatched_secrets(t *testing.T) {
	// Given
	token := "route-token"
	tests := []struct {
		name   string
		mode   routing.UpstreamAuthMode
		secret *UpstreamSecret
	}{
		{name: "headers envelope for bearer", mode: routing.UpstreamAuthStaticBearer, secret: &UpstreamSecret{Headers: map[string]string{"X-API-Key": "route-key"}}},
		{name: "bearer envelope for headers", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{BearerToken: &token}},
		{name: "empty bearer", mode: routing.UpstreamAuthStaticBearer, secret: &UpstreamSecret{}},
		{name: "empty headers", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			write := validRouteWrite()
			write.UpstreamAuthMode = test.mode
			write.UpstreamSecret = test.secret

			// When
			err := validateRouteWrite(write, true)

			// Then
			if err == nil {
				t.Fatal("runtime-incompatible secret was accepted")
			}
		})
	}
}

func validRouteWrite() RouteWrite {
	return RouteWrite{Slug: "weather", DisplayName: "Weather", UpstreamURL: "https://example.test/mcp",
		UpstreamAuthMode: routing.UpstreamAuthNone, Enabled: true, RequestTimeout: time.Second}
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
