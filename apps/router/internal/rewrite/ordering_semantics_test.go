package rewrite

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPreview_orders_rules_by_priority_createdAt_then_ID(t *testing.T) {
	// Given
	createdFirst := time.Date(2026, time.July, 12, 9, 0, 0, 0, time.UTC)
	createdLast := createdFirst.Add(time.Hour)
	rules := []RewriteRule{
		{ID: "a-later", Enabled: true, Priority: 10, CreatedAt: createdLast, Operations: setOrder("third")},
		{ID: "z-earlier", Enabled: true, Priority: 10, CreatedAt: createdFirst, Operations: setOrder("first")},
		{ID: "a-earlier", Enabled: true, Priority: 10, CreatedAt: createdFirst, Operations: setOrder("second")},
		{ID: "lowest-priority", Enabled: true, Priority: 5, CreatedAt: createdLast, Operations: setOrder("priority-first")},
	}

	// When
	result, err := Preview(rewriteRequest(`{"params":{}}`), rules)

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if got := strings.Join(result.MatchedRules, ","); got != "lowest-priority,a-earlier,z-earlier,a-later" {
		t.Fatalf("matched rules = %q", got)
	}
	if got := decodeBody(t, result.Body)["params"].(map[string]any)["order"]; got != "third" {
		t.Fatalf("order = %#v", got)
	}
}

func TestValidateRule_enforces_operation_conflict_decision_table(t *testing.T) {
	tests := []struct {
		name       string
		operations []RewriteOperation
		wantErr    error
	}{
		{name: "replace body is valid when sole operation", operations: []RewriteOperation{replaceBody()}},
		{name: "replace body is invalid before set", operations: []RewriteOperation{replaceBody(), setPath("/params/value", `1`)}, wantErr: ErrInvalidRule},
		{name: "set is invalid before replace body", operations: []RewriteOperation{setPath("/params/value", `1`), replaceBody()}, wantErr: ErrInvalidRule},
		{name: "repeated set on same path is valid", operations: []RewriteOperation{setPath("/params/value", `1`), setPath("/params/value", `2`)}},
		{name: "delete then set on same path is valid", operations: []RewriteOperation{deletePath("/params/value"), setPath("/params/value", `2`)}},
		{name: "delete ancestor then set descendant is invalid", operations: []RewriteOperation{deletePath("/params"), setPath("/params/value", `2`)}, wantErr: ErrMutationConflict},
		{name: "delete ancestor then delete descendant is invalid", operations: []RewriteOperation{deletePath("/params"), deletePath("/params/value")}, wantErr: ErrMutationConflict},
		{name: "escaped delete ancestor then set descendant is invalid", operations: []RewriteOperation{deletePath("/custom~1key"), setPath("/custom~1key/value", `2`)}, wantErr: ErrMutationConflict},
		{name: "set ancestor then descendant is valid", operations: []RewriteOperation{setPath("/params", `{}`), setPath("/params/value", `2`)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given
			rule := RewriteRule{ID: "rule", Enabled: true, Operations: test.operations}

			// When
			err := ValidateRule(rule)

			// Then
			if test.wantErr == nil && err != nil {
				t.Fatalf("ValidateRule() error = %v", err)
			}
			if test.wantErr != nil && !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidateRule() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestPreview_applies_valid_same_rule_conflicts_in_operation_order(t *testing.T) {
	// Given
	rule := RewriteRule{ID: "ordered", Enabled: true, Operations: []RewriteOperation{
		setPath("/params/repeated", `1`),
		setPath("/params/repeated", `2`),
		deletePath("/params/restored"),
		setPath("/params/restored", `3`),
	}}

	// When
	result, err := Preview(rewriteRequest(`{"params":{"restored":0}}`), []RewriteRule{rule})

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	params := decodeBody(t, result.Body)["params"].(map[string]any)
	if params["repeated"].(json.Number).String() != "2" || params["restored"].(json.Number).String() != "3" {
		t.Fatalf("params = %#v", params)
	}
}

func TestPreview_allows_cross_rule_delete_ancestor_then_set_descendant(t *testing.T) {
	// Given
	rules := []RewriteRule{
		{ID: "delete", Enabled: true, Priority: 1, Operations: []RewriteOperation{deletePath("/params")}},
		{ID: "set", Enabled: true, Priority: 2, Operations: []RewriteOperation{setPath("/params/value", `2`)}},
	}

	// When
	result, err := Preview(rewriteRequest(`{"params":{"old":true}}`), rules)

	// Then
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if got := decodeBody(t, result.Body)["params"].(map[string]any)["value"].(json.Number); got.String() != "2" {
		t.Fatalf("value = %v", got)
	}
}

func TestPreview_rejects_malformed_pointer_and_array_indexes(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr error
	}{
		{name: "pointer without leading slash", path: "params/items/0", wantErr: ErrInvalidPath},
		{name: "invalid pointer escape", path: "/params/~2items", wantErr: ErrInvalidPath},
		{name: "array append token", path: "/params/items/-", wantErr: ErrInvalidArrayIndex},
		{name: "array index with leading zero", path: "/params/items/01", wantErr: ErrInvalidArrayIndex},
		{name: "array index outside bounds", path: "/params/items/1", wantErr: ErrInvalidArrayIndex},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given
			rule := RewriteRule{ID: "invalid", Enabled: true, Operations: []RewriteOperation{setPath(test.path, `true`)}}

			// When
			_, err := Preview(rewriteRequest(`{"params":{"items":[false]}}`), []RewriteRule{rule})

			// Then
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Preview() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func setOrder(value string) []RewriteOperation {
	return []RewriteOperation{setPath("/params/order", `"`+value+`"`)}
}

func setPath(path, value string) RewriteOperation {
	return RewriteOperation{Op: OperationSet, Path: path, Value: json.RawMessage(value)}
}

func deletePath(path string) RewriteOperation {
	return RewriteOperation{Op: OperationDelete, Path: path}
}

func replaceBody() RewriteOperation {
	return RewriteOperation{Op: OperationReplaceBody, Value: json.RawMessage(`{"params":{}}`)}
}
