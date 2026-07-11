package rewrite

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/routing"
)

type staticRepository struct{ rules []RewriteRule }

func (repository staticRepository) ListEnabledByRouteID(context.Context, string) ([]RewriteRule, error) {
	return repository.rules, nil
}

func TestEngine_Rewrite_injects_identity_for_toolsCall(t *testing.T) {
	// Given
	engine := NewEngine(staticRepository{rules: []RewriteRule{{
		ID: "inject", Enabled: true, MatchMethod: "tools/call", MatchName: "weather",
		Operations: []RewriteOperation{
			{Op: OperationSet, Path: "/params/_meta/subject", Value: json.RawMessage(`"${identity.sub}"`)},
			{Op: OperationSet, Path: "/params/arguments/request", Value: json.RawMessage(`"route=${request.route}, id=${request.request_id}"`)},
		},
	}}})
	request := rewriteRequest(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"weather","arguments":{}}}`)

	// When
	result, err := engine.Rewrite(context.Background(), request)

	// Then
	if err != nil {
		t.Fatalf("Rewrite() error = %v", err)
	}
	got := decodeBody(t, result.Body)
	params := got["params"].(map[string]any)
	if params["_meta"].(map[string]any)["subject"] != "subject-1" {
		t.Fatalf("subject = %#v", params["_meta"])
	}
	if params["arguments"].(map[string]any)["request"] != "route=example, id=request-1" {
		t.Fatalf("arguments = %#v", params["arguments"])
	}
}

func TestValidateRule_rejects_protected_and_escaped_paths(t *testing.T) {
	tests := []RewriteOperation{
		{Op: OperationSet, Path: "/method", Value: json.RawMessage(`"x"`)},
		{Op: OperationDelete, Path: "/other/value"},
		{Op: OperationSet, Path: "/params/~2bad", Value: json.RawMessage(`null`)},
	}
	for _, operation := range tests {
		t.Run(operation.Path, func(t *testing.T) {
			// Given
			rule := RewriteRule{Operations: []RewriteOperation{operation}}

			// When
			err := ValidateRule(rule)

			// Then
			if !errors.Is(err, ErrInvalidPath) && !errors.Is(err, ErrForbiddenPath) {
				t.Fatalf("ValidateRule() error = %v", err)
			}
		})
	}
}

func TestEngine_Rewrite_returns_sanitized_errors_for_malformed_and_oversized_bodies(t *testing.T) {
	// Given
	engine := NewEngine(staticRepository{})

	// When
	_, malformedErr := engine.Rewrite(context.Background(), rewriteRequest(`{"params":`))
	_, oversizedErr := engine.Rewrite(context.Background(), Request{Body: make([]byte, DefaultMaxBodyBytes+1)})

	// Then
	if !errors.Is(malformedErr, ErrMalformedJSON) {
		t.Fatalf("malformed error = %v", malformedErr)
	}
	if !errors.Is(oversizedErr, ErrBodyTooLarge) {
		t.Fatalf("oversized error = %v", oversizedErr)
	}
}

func TestPreview_matches_exact_values_and_applies_priority_then_ID_order(t *testing.T) {
	// Given
	request := rewriteRequest(`{"id":1,"method":"tools/call","params":{"name":"weather"}}`)
	rules := []RewriteRule{
		{ID: "z", Enabled: true, Priority: 2, Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/order", Value: json.RawMessage(`"last"`)}}},
		{ID: "a", Enabled: true, Priority: 2, MatchMethod: "tools/call", MatchName: "weather", Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/order", Value: json.RawMessage(`"first"`)}}},
		{ID: "skip", Enabled: false, Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/skip", Value: json.RawMessage(`true`)}}},
		{ID: "miss", Enabled: true, MatchName: "other", Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/miss", Value: json.RawMessage(`true`)}}},
	}

	// When
	result, err := Preview(request, rules)

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if got := strings.Join(result.MatchedRules, ","); got != "a,z" {
		t.Fatalf("matched rules = %q", got)
	}
	if got := decodeBody(t, result.Body)["params"].(map[string]any)["order"]; got != "last" {
		t.Fatalf("order = %#v", got)
	}
}

func TestPreview_creates_object_parents_and_handles_arrays_and_deletes(t *testing.T) {
	// Given
	request := rewriteRequest(`{"params":{"arguments":{"items":["a","b","c"]}}}`)
	rules := []RewriteRule{{ID: "mutate", Enabled: true, Operations: []RewriteOperation{
		{Op: OperationSet, Path: "/params/_meta/nested/value", Value: json.RawMessage(`true`)},
		{Op: OperationSet, Path: "/params/arguments/items/1", Value: json.RawMessage(`"B"`)},
		{Op: OperationDelete, Path: "/params/arguments/items/0"},
		{Op: OperationDelete, Path: "/params/missing"},
	}}}

	// When
	result, err := Preview(request, rules)

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	params := decodeBody(t, result.Body)["params"].(map[string]any)
	if got := params["_meta"].(map[string]any)["nested"].(map[string]any)["value"]; got != true {
		t.Fatalf("nested value = %#v", got)
	}
	items := params["arguments"].(map[string]any)["items"].([]any)
	if got := strings.Join([]string{items[0].(string), items[1].(string)}, ","); got != "B,c" {
		t.Fatalf("items = %#v", items)
	}
}

func TestPreview_preserves_exact_template_types_and_rejects_invalid_templates(t *testing.T) {
	// Given
	request := rewriteRequest(`{"id":99,"params":{}}`)
	rules := []RewriteRule{{ID: "templates", Enabled: true, Operations: []RewriteOperation{
		{Op: OperationSet, Path: "/params/groups", Value: json.RawMessage(`"${identity.groups}"`)},
		{Op: OperationSet, Path: "/params/id", Value: json.RawMessage(`"${request.id}"`)},
		{Op: OperationSet, Path: "/params/login", Value: json.RawMessage(`"user=${identity.loginid}"`)},
	}}}

	// When
	result, err := Preview(request, rules)
	unknownErr := ValidateRule(RewriteRule{Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/x", Value: json.RawMessage(`"${identity.unknown}"`)}}})
	groupsErr := ValidateRule(RewriteRule{Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/x", Value: json.RawMessage(`"groups=${identity.groups}"`)}}})
	malformedErr := ValidateRule(RewriteRule{Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/x", Value: json.RawMessage(`"${identity.sub}-${unterminated"`)}}})

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	params := decodeBody(t, result.Body)["params"].(map[string]any)
	if got := params["groups"].([]any); len(got) != 2 || got[0] != "group-a" {
		t.Fatalf("groups = %#v", got)
	}
	if got := params["id"].(json.Number); got.String() != "99" {
		t.Fatalf("id = %#v", got)
	}
	if params["login"] != "user=login-1" {
		t.Fatalf("login = %#v", params["login"])
	}
	if !errors.Is(unknownErr, ErrInvalidTemplate) || !errors.Is(groupsErr, ErrInvalidTemplate) || !errors.Is(malformedErr, ErrInvalidTemplate) {
		t.Fatalf("template errors = %v, %v, %v", unknownErr, groupsErr, malformedErr)
	}
}

func TestPreview_rejects_array_shape_and_scalar_conflicts(t *testing.T) {
	// Given
	request := rewriteRequest(`{"params":{"arguments":{"items":["a"],"scalar":true}}}`)
	arrayRule := RewriteRule{Enabled: true, Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/arguments/items/-", Value: json.RawMessage(`"b"`)}}}
	conflictRule := RewriteRule{Enabled: true, Operations: []RewriteOperation{{Op: OperationSet, Path: "/params/arguments/scalar/value", Value: json.RawMessage(`1`)}}}

	// When
	_, arrayErr := Preview(request, []RewriteRule{arrayRule})
	_, conflictErr := Preview(request, []RewriteRule{conflictRule})

	// Then
	if !errors.Is(arrayErr, ErrInvalidArrayIndex) {
		t.Fatalf("array error = %v", arrayErr)
	}
	if !errors.Is(conflictErr, ErrMutationConflict) {
		t.Fatalf("conflict error = %v", conflictErr)
	}
}

func TestPreview_returns_no_result_when_any_operation_fails(t *testing.T) {
	// Given
	request := rewriteRequest(`{"params":{"arguments":{"scalar":true}}}`)
	rules := []RewriteRule{{Enabled: true, Operations: []RewriteOperation{
		{Op: OperationSet, Path: "/params/applied", Value: json.RawMessage(`true`)},
		{Op: OperationSet, Path: "/params/arguments/scalar/value", Value: json.RawMessage(`1`)},
	}}}

	// When
	result, err := Preview(request, rules)

	// Then
	if !errors.Is(err, ErrMutationConflict) {
		t.Fatalf("Preview() error = %v", err)
	}
	if result.Body != nil || len(result.MatchedRules) != 0 {
		t.Fatalf("result after failed rewrite = %#v", result)
	}
	if string(request.Body) != `{"params":{"arguments":{"scalar":true}}}` {
		t.Fatalf("request body changed = %s", request.Body)
	}
}

func rewriteRequest(body string) Request {
	return Request{
		Body: []byte(body),
		Identity: identity.Identity{
			Subject: "subject-1", LoginID: "login-1", Issuer: "issuer-1", Groups: []string{"group-a", "group-b"},
		},
		Route: routing.Route{ID: "route-1", Slug: "example"}, RequestID: "request-1",
	}
}

func decodeBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	var value map[string]any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	return value
}
