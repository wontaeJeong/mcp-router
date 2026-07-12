package rewrite

import (
	"encoding/json"
	"errors"
	"testing"

	"mcp-router/apps/router/internal/identity"
)

func TestTemplateValues_expands_fixed_aliases_and_projected_custom_claims(t *testing.T) {
	// Given
	values := templateValues{
		subject: "subject-1", issuer: "issuer-1", audience: []any{"client"}, loginID: "alice", username: "alice", email: "alice@example.test",
		groups: []string{"operators"}, roles: []string{"editor"}, claims: map[string]any{
			"employee_id": json.Number("42"), "enabled": true, "realm_access": map[string]any{"roles": []any{"editor"}},
		},
	}

	// When
	alias, aliasErr := values.expandString("${identity.email}")
	custom, customErr := values.expandString("${claims.realm_access.roles}")
	interpolated, interpolateErr := values.expandString("employee=${claims.employee_id}, enabled=${claims.enabled}")

	// Then
	if aliasErr != nil || customErr != nil || interpolateErr != nil {
		t.Fatalf("template errors = %v, %v, %v", aliasErr, customErr, interpolateErr)
	}
	if alias != "alice@example.test" || interpolated != "employee=42, enabled=true" {
		t.Fatalf("expanded values = %#v, %#v", alias, interpolated)
	}
	for template, expected := range map[string]any{
		"${identity.sub}": "subject-1", "${identity.issuer}": "issuer-1", "${identity.loginid}": "alice",
		"${identity.username}": "alice", "${identity.groups}": []any{"operators"}, "${identity.roles}": []any{"editor"},
	} {
		expanded, err := values.expandString(template)
		if err != nil || !sameJSONValue(expanded, expected) {
			t.Fatalf("%s = %#v, error = %v", template, expanded, err)
		}
	}
	roles, ok := custom.([]any)
	if !ok || len(roles) != 1 || roles[0] != "editor" {
		t.Fatalf("custom roles = %#v", custom)
	}
}

func sameJSONValue(left any, right any) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON)
}

func TestTemplateValues_rejects_unknown_missing_and_null_claims(t *testing.T) {
	// Given
	values := templateValues{claims: map[string]any{"null": nil, "object": map[string]any{"role": "editor"}}}
	tests := []string{"${claims.unknown}", "${claims.null}", "${claims..roles}"}

	for _, template := range tests {
		t.Run(template, func(t *testing.T) {
			// When
			_, err := values.expandString(template)

			// Then
			if !errors.Is(err, ErrInvalidTemplate) {
				t.Fatalf("template error = %v", err)
			}
		})
	}
}

func TestTemplateValues_copies_projected_collection_values(t *testing.T) {
	// Given
	claims := map[string]any{"profile": map[string]any{"roles": []any{"editor"}}}
	values := templateValues{claims: claims}

	// When
	expanded, err := values.expandString("${claims.profile}")
	expanded.(map[string]any)["roles"].([]any)[0] = "changed"

	// Then
	if err != nil || claims["profile"].(map[string]any)["roles"].([]any)[0] != "editor" {
		t.Fatalf("expanded = %#v, source = %#v, error = %v", expanded, claims, err)
	}
}

func TestTemplatesFor_includes_verified_identity_projection(t *testing.T) {
	// Given
	request := rewriteRequest(`{"id":1}`)
	request.Identity = identity.Identity{Audience: []any{"client"}, Username: "alice", Email: "alice@example.test", Roles: []string{"editor"}, Claims: map[string]any{"department": "operations"}}

	// When
	values := templatesFor(request, map[string]any{"id": json.Number("1")})
	department, err := values.expandString("${claims.department}")

	// Then
	if err != nil || department != "operations" {
		t.Fatalf("department = %#v, error = %v", department, err)
	}
}
