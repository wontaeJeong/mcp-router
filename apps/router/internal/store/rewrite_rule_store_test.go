package store

import (
	"errors"
	"strings"
	"testing"
	"time"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/rewrite"
)

func TestRewriteRuleSQL_orders_by_priority_creation_and_id(t *testing.T) {
	want := "ORDER BY priority ASC, created_at ASC, id ASC"
	for name, query := range map[string]string{"all": listRulesSQL, "enabled": listEnabledRulesSQL} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(query, want) {
				t.Fatalf("query = %q, want %q", query, want)
			}
		})
	}
}

func TestRewriteRuleStore_projection_preserves_created_at(t *testing.T) {
	createdAt := time.Date(2026, time.July, 13, 12, 0, 0, 0, time.UTC)
	projected := projectRewriteRules([]admin.RewriteRule{{ID: "rule", CreatedAt: createdAt}})
	if !projected[0].CreatedAt.Equal(createdAt) {
		t.Fatalf("CreatedAt = %v, want %v", projected[0].CreatedAt, createdAt)
	}
}

func TestMarshalOperations_rejects_malformed_pointer(t *testing.T) {
	// Given
	operations := []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/params/~x", Value: []byte(`"tools/call"`)}}

	// When
	_, err := marshalOperations(operations)

	// Then
	if !errors.Is(err, admin.ErrInvalidRule) {
		t.Fatalf("error = %v, want ErrInvalidRule", err)
	}
}

func TestMarshalOperations_accepts_shared_replace_body_contract(t *testing.T) {
	// Given
	operations := []rewrite.RewriteOperation{{Op: rewrite.OperationReplaceBody, Path: "", Value: []byte(`{"jsonrpc":"2.0","method":"tools/list"}`)}}

	// When
	_, err := marshalOperations(operations)

	// Then
	if err != nil {
		t.Fatalf("marshal replace body: %v", err)
	}
}

func TestMarshalOperations_rejects_shared_operation_conflicts(t *testing.T) {
	// Given
	tests := []struct {
		name       string
		operations []rewrite.RewriteOperation
	}{
		{name: "mixed replacement", operations: []rewrite.RewriteOperation{
			{Op: rewrite.OperationReplaceBody, Path: "", Value: []byte(`{"jsonrpc":"2.0"}`)},
			{Op: rewrite.OperationSet, Path: "/method", Value: []byte(`"tools/list"`)},
		}},
		{name: "deleted ancestor", operations: []rewrite.RewriteOperation{
			{Op: rewrite.OperationDelete, Path: "/params"},
			{Op: rewrite.OperationSet, Path: "/params/name", Value: []byte(`"weather"`)},
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			_, err := marshalOperations(test.operations)

			// Then
			if !errors.Is(err, admin.ErrInvalidRule) {
				t.Fatalf("error = %v, want ErrInvalidRule", err)
			}
		})
	}
}
