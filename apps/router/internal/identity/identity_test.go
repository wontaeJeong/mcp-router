package identity

import (
	"context"
	"encoding/json"
	"testing"
)

func TestIdentity_context_round_trips_validated_principal(t *testing.T) {
	// Given
	principal := &Identity{Subject: "subject-1", LoginID: "alice"}

	// When
	stored, found := FromContext(WithContext(context.Background(), principal))

	// Then
	if !found || stored != principal {
		t.Fatalf("stored principal = %#v, found = %t", stored, found)
	}
}

func TestProjectClaims_projects_only_allowed_non_denied_paths_with_copies(t *testing.T) {
	// Given
	source := map[string]any{
		"employee_id": json.Number("42"), "unknown": "hidden", "profile": map[string]any{
			"roles": []any{"editor"}, "secret": "hidden",
		},
	}

	// When
	projected := ProjectClaims(source, []string{"employee_id", "profile.roles", "profile.secret"}, []string{"profile.secret"}, false)
	projected["profile"].(map[string]any)["roles"].([]any)[0] = "changed"

	// Then
	if _, found := projected["unknown"]; found {
		t.Fatalf("unknown claim projected: %#v", projected)
	}
	if _, found := projected["profile"].(map[string]any)["secret"]; found {
		t.Fatalf("denied claim projected: %#v", projected)
	}
	if source["profile"].(map[string]any)["roles"].([]any)[0] != "editor" {
		t.Fatalf("source was mutated: %#v", source)
	}
	if value, ok := projected["employee_id"].(json.Number); !ok || value.String() != "42" {
		t.Fatalf("number claim = %#v", projected)
	}
}

func TestLookupClaim_rejects_missing_and_null_values(t *testing.T) {
	// Given
	claims := map[string]any{"present": "value", "null": nil}

	// When
	present, presentOK := LookupClaim(claims, "present")
	_, missingOK := LookupClaim(claims, "missing")
	_, nullOK := LookupClaim(claims, "null")

	// Then
	if !presentOK || present != "value" || missingOK || nullOK {
		t.Fatalf("lookup results = %#v, %t, %t", present, missingOK, nullOK)
	}
}
