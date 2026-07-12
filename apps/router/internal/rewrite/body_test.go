package rewrite

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestValidateOperation_permits_envelope_fields_but_reserves_root_for_replace_body(t *testing.T) {
	// Given
	operations := []RewriteOperation{{Op: OperationSet, Path: "/method", Value: json.RawMessage(`"tools/list"`)}, {Op: OperationSet, Path: "", Value: json.RawMessage(`{"jsonrpc":"2.0"}`)}}

	// When
	envelopeErr := ValidateOperation(operations[0])
	rootErr := ValidateOperation(operations[1])

	// Then
	if envelopeErr != nil || !errors.Is(rootErr, ErrInvalidPath) {
		t.Fatalf("envelope error = %v, root error = %v", envelopeErr, rootErr)
	}
}

func TestPreview_supports_every_RFC6901_body_target_and_typed_claim_values(t *testing.T) {
	// Given
	request := rewriteRequest(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"weather","items":[{"old":true}]},"custom/key":{"tilde~key":null}}`)
	request.Identity.Claims = map[string]any{"object": map[string]any{"nested": true}, "array": []any{json.Number("7"), false}, "number": json.Number("42"), "bool": true}
	rules := []RewriteRule{{ID: "trusted-body", Enabled: true, Operations: []RewriteOperation{
		{Op: OperationSet, Path: "/jsonrpc", Value: json.RawMessage(`"2.0"`)}, {Op: OperationSet, Path: "/id", Value: json.RawMessage(`"request-1"`)}, {Op: OperationSet, Path: "/method", Value: json.RawMessage(`"tools/list"`)},
		{Op: OperationSet, Path: "/custom~1key/tilde~0key", Value: json.RawMessage(`"${claims.object}"`)}, {Op: OperationSet, Path: "/params/items/0/claim-array", Value: json.RawMessage(`"${claims.array}"`)},
		{Op: OperationSet, Path: "/params/number", Value: json.RawMessage(`"${claims.number}"`)}, {Op: OperationSet, Path: "/params/bool", Value: json.RawMessage(`"${claims.bool}"`)}, {Op: OperationSet, Path: "/params/summary", Value: json.RawMessage(`"object=${claims.object}, array=${claims.array}"`)},
	}}}

	// When
	result, err := Preview(request, rules)

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	got := decodeBody(t, result.Body)
	params := got["params"].(map[string]any)
	if got["id"] != "request-1" || got["method"] != "tools/list" || got["custom/key"].(map[string]any)["tilde~key"].(map[string]any)["nested"] != true || params["number"].(json.Number).String() != "42" || params["bool"] != true || params["summary"] != `object={"nested":true}, array=[7,false]` {
		t.Fatalf("rewritten body = %#v", got)
	}
}

func TestPreview_replaces_root_and_fails_atomically_on_limit_or_missing_claim(t *testing.T) {
	// Given
	request := rewriteRequest(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	replace := RewriteRule{ID: "replace", Enabled: true, Operations: []RewriteOperation{{Op: OperationReplaceBody, Value: json.RawMessage(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"weather"}}`)}}}
	overflow := RewriteRule{ID: "overflow", Enabled: true, Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/value", Value: json.RawMessage(`"12345"`)}}}
	missing := RewriteRule{ID: "missing", Enabled: true, Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/applied", Value: json.RawMessage(`true`)}, {Op: OperationSet, Path: "/params/claim", Value: json.RawMessage(`"${claims.null}"`)}}}
	request.Identity.Claims = map[string]any{"null": nil}

	// When
	replaced, replaceErr := Preview(request, []RewriteRule{replace})
	_, overflowErr := preview(request, []RewriteRule{overflow}, len(request.Body))
	failed, missingErr := Preview(request, []RewriteRule{missing})

	// Then
	if replaceErr != nil || decodeBody(t, replaced.Body)["id"].(json.Number).String() != "2" || !errors.Is(overflowErr, ErrBodyTooLarge) || !errors.Is(missingErr, ErrInvalidTemplate) || failed.Body != nil {
		t.Fatalf("replace=%#v replaceErr=%v overflowErr=%v failed=%#v missingErr=%v", replaced, replaceErr, overflowErr, failed, missingErr)
	}
}

func TestPreview_rejects_non_object_replace_body_roots(t *testing.T) {
	tests := []struct {
		name   string
		value  json.RawMessage
		claims map[string]any
	}{
		{name: "null", value: json.RawMessage(`null`)},
		{name: "array", value: json.RawMessage(`[]`)},
		{name: "scalar", value: json.RawMessage(`"not a JSON-RPC request"`)},
		{name: "expanded scalar", value: json.RawMessage(`"${claims.scalar}"`), claims: map[string]any{"scalar": "not a JSON-RPC request"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given
			request := rewriteRequest(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
			request.Identity.Claims = test.claims
			rules := []RewriteRule{{ID: "replace", Enabled: true, Operations: []RewriteOperation{{Op: OperationReplaceBody, Value: test.value}}}}

			// When
			result, err := Preview(request, rules)

			// Then
			if !errors.Is(err, ErrInvalidTemplate) || result.Body != nil {
				t.Fatalf("result = %#v, error = %v", result, err)
			}
		})
	}
}
