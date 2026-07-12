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

func TestValidateRuleWrite_accepts_shared_replace_body_and_full_pointer_operations(t *testing.T) {
	// Given
	write := RewriteRuleWrite{Name: "rewrite envelope", Version: 0, Operations: []rewrite.RewriteOperation{
		{Op: rewrite.OperationSet, Path: "/method", Value: json.RawMessage(`"${claims.department}"`)},
		{Op: rewrite.OperationReplaceBody, Path: "", Value: json.RawMessage(`{"jsonrpc":"2.0","method":"${identity.loginid}"}`)},
	}}

	// When
	err := validateRuleWrite(write, NewRewriteContext([]string{"department"}, nil, false))

	// Then
	if err != nil {
		t.Fatalf("validate rule write: %v", err)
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
