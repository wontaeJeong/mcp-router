package admin

import (
	"os"
	"strings"
	"testing"
)

func TestAdminOpenAPI_documents_handler_authentication_and_request_constraints(t *testing.T) {
	// Given
	contract, err := os.ReadFile("../../../../contracts/openapi/admin.yaml")
	if err != nil {
		t.Fatalf("read OpenAPI contract: %v", err)
	}
	content := string(contract)
	operations := map[string][]string{
		"getAdminIdentity":        {"401", "403"},
		"logoutAdmin":             {"401", "403"},
		"listMCPs":                {"400", "401", "403"},
		"createMCP":               {"400", "401", "403", "409", "422"},
		"getMCP":                  {"400", "401", "403", "404"},
		"updateMCP":               {"400", "401", "403", "404", "409", "422"},
		"deleteMCP":               {"400", "401", "403", "404", "409"},
		"testRouteConnection":     {"400", "401", "403", "404"},
		"listRewriteRules":        {"400", "401", "403", "404"},
		"createRewriteRule":       {"400", "401", "403", "404", "409", "422"},
		"updateRewriteRule":       {"400", "401", "403", "404", "409", "422"},
		"deleteRewriteRule":       {"400", "401", "403", "404", "409"},
		"previewRewrite":          {"400", "401", "403", "404", "422"},
		"getRewriteContextSchema": {"401", "403"},
		"listAuditEvents":         {"400", "401", "403"},
	}

	// When
	for operation, statuses := range operations {
		for _, status := range statuses {
			// Then
			if !operationDocumentsResponse(content, operation, status) {
				t.Errorf("%s does not document HTTP %s", operation, status)
			}
		}
	}
	if operationDocumentsResponse(content, "createMCP", "404") {
		t.Error("createMCP documents unreachable HTTP 404")
	}
	if !strings.Contains(content, "required: [sub, loginid, issuer]") {
		t.Error("preview groups are required in OpenAPI but optional in the handler")
	}
	if !strings.Contains(content, "$ref: '#/components/schemas/MCPUpdateWrite'") || !strings.Contains(content, "MCPUpdateWrite:") || !strings.Contains(content, "minimum: 1") {
		t.Error("route PUT version contract does not require a positive version")
	}
	for _, required := range []string{"/api/v1/mcps:", "/api/v1/mcps/{id}/rewrite-rules/{rule_id}:", "mcpName:", "mcpId:"} {
		if !strings.Contains(content, required) {
			t.Errorf("OpenAPI contract missing %q", required)
		}
	}
	for _, constraint := range []string{"pattern: '.*\\S.*'", "priority: { type: integer, minimum: 0, maximum: 1000000 }"} {
		if !strings.Contains(content, constraint) {
			t.Errorf("OpenAPI contract missing rewrite rule constraint %q", constraint)
		}
	}
	for _, routeContract := range []string{"MCPName:", "BearerSecret:", "HeaderSecret:", "required: [bearerToken]", "required: [headers]", "not:", "enum: [admin, api, healthz, readyz"} {
		if !strings.Contains(content, routeContract) {
			t.Errorf("OpenAPI contract missing route contract %q", routeContract)
		}
	}
	if strings.Contains(content, "/api/admin/") || strings.Contains(content, "upstreamSecret: false") {
		t.Error("OpenAPI retains a legacy path or leaks write fields into response schemas")
	}
}

func operationDocumentsResponse(contract string, operation string, status string) bool {
	start := strings.Index(contract, "operationId: "+operation)
	if start < 0 {
		return false
	}
	section := contract[start:]
	if next := strings.Index(section[len("operationId: "):], "operationId:"); next >= 0 {
		section = section[:len("operationId: ")+next]
	}
	return strings.Contains(section, "'"+status+"':\n          $ref: '#/components/responses/")
}
