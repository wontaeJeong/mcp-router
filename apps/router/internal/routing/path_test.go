package routing

import "testing"

func TestMCPNameFromPath_returnsName_when_pathMatchesPRDContract(t *testing.T) {
	for _, path := range []string{"/mock/mcp", "/a/mcp", "/github-enterprise/mcp", "/" + "a23456789012345678901234567890123456789012345678901234567890123" + "/mcp"} {
		t.Run(path, func(t *testing.T) {
			// When
			name, ok := mcpNameFromPath(path)

			// Then
			if !ok {
				t.Fatal("path was rejected")
			}
			if name != path[1:len(path)-4] {
				t.Fatalf("name = %q, want %q", name, path[1:len(path)-4])
			}
		})
	}
}

func TestMCPNameFromPath_rejectsReservedOrMalformedName(t *testing.T) {
	paths := []string{
		"/admin/mcp", "/api/mcp", "/healthz/mcp", "/readyz/mcp", "/metrics/mcp",
		"/debug/mcp", "/static/mcp", "/assets/mcp", "/v1/mcp", "/.well-known/mcp",
		"/mcp/mock", "//mcp", "/1mock/mcp", "/Mock/mcp", "/mock_/mcp", "/-mock/mcp",
		"/mock/mcp/", "/mock/mcp/extra", "/mock%2Fmcp/mcp",
		"/" + "a234567890123456789012345678901234567890123456789012345678901234" + "/mcp",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			// When
			_, ok := mcpNameFromPath(path)

			// Then
			if ok {
				t.Fatal("path was accepted")
			}
		})
	}
}
