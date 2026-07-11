package rewrite

import (
	"context"
	"testing"
)

func TestEngine_Rewrite_isSafeWithNilRepository(t *testing.T) {
	// Given
	engine := NewEngine(nil)
	request := rewriteRequest(`{"params":{}}`)

	// When
	result, err := engine.Rewrite(context.Background(), request)

	// Then
	if err != nil {
		t.Fatalf("Rewrite() error = %v", err)
	}
	if string(result.Body) != string(request.Body) {
		t.Fatalf("body = %s, want %s", result.Body, request.Body)
	}
}
