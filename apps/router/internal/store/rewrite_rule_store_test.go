package store

import (
	"errors"
	"testing"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/rewrite"
)

func TestMarshalOperations_rejects_non_params_target(t *testing.T) {
	// Given
	operations := []rewrite.RewriteOperation{{Op: rewrite.OperationSet, Path: "/method", Value: []byte(`"tools/call"`)}}

	// When
	_, err := marshalOperations(operations)

	// Then
	if !errors.Is(err, admin.ErrInvalidRule) {
		t.Fatalf("error = %v, want ErrInvalidRule", err)
	}
}
