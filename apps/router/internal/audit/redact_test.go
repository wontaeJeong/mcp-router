package audit

import (
	"encoding/json"
	"testing"
)

func TestRedactDocument_keeps_only_auditable_scalars(t *testing.T) {
	// Given
	document := json.RawMessage(`{"mcpId":"mcp-1","mcpName":"weather","enabled":true,"version":2,"upstreamSecret":"private","operations":[{"value":"private"}]}`)

	// When
	redacted, err := RedactDocument(document)
	if err != nil {
		t.Fatalf("redact document: %v", err)
	}

	// Then
	want := `{"enabled":true,"mcpId":"mcp-1","mcpName":"weather","version":2}`
	if string(redacted) != want {
		t.Fatalf("redacted document = %s, want %s", redacted, want)
	}
}

func TestRedactDocument_rejects_non_object(t *testing.T) {
	// Given
	document := json.RawMessage(`["secret"]`)

	// When
	_, err := RedactDocument(document)

	// Then
	if err == nil {
		t.Fatal("expected an error")
	}
}
