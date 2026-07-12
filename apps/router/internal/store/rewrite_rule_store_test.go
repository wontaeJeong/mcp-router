package store

import (
	"errors"
	"testing"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/rewrite"
)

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
