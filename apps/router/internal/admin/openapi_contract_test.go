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
		"listRoutes":         {"401"},
		"createRoute":        {"401", "403"},
		"getRoute":           {"401"},
		"updateRoute":        {"401", "403"},
		"deleteRoute":        {"401", "403"},
		"testRouteConnection": {"401", "403"},
		"listRewriteRules":   {"401"},
		"createRewriteRule":  {"401", "403"},
		"updateRewriteRule":  {"401", "403"},
		"deleteRewriteRule":  {"401", "403"},
		"previewRewrite":     {"401", "403"},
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
	if !strings.Contains(content, "required: [sub, loginid, issuer]") {
		t.Error("preview groups are required in OpenAPI but optional in the handler")
	}
	if !strings.Contains(content, "$ref: '#/components/schemas/RouteUpdateWrite'") || !strings.Contains(content, "RouteUpdateWrite:") || !strings.Contains(content, "minimum: 1") {
		t.Error("route PUT version contract does not require a positive version")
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
