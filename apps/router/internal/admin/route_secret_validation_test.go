package admin

import (
	"testing"

	"mcp-router/apps/router/internal/routing"
)

func TestValidateRouteWrite_rejects_credentials_that_runtime_cannot_consume(t *testing.T) {
	// Given
	invalidBearer := "route-token\r\nInjected: value"
	tests := []struct {
		name   string
		mode   routing.UpstreamAuthMode
		secret *UpstreamSecret
	}{
		{name: "bearer control bytes", mode: routing.UpstreamAuthStaticBearer, secret: &UpstreamSecret{BearerToken: &invalidBearer}},
		{name: "header control bytes", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{Headers: map[string]string{"X-API-Key": "route-key\x00"}}},
		{name: "invalid header name", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{Headers: map[string]string{"Bad Header": "route-key"}}},
		{name: "hop by hop header", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{Headers: map[string]string{"Connection": "keep-alive"}}},
		{name: "trusted identity header", mode: routing.UpstreamAuthStaticHeaders, secret: &UpstreamSecret{Headers: map[string]string{"X-MCP-Router-Subject": "spoofed"}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			write := validRouteWrite()
			write.UpstreamAuthMode = test.mode
			write.UpstreamSecret = test.secret

			// When
			err := validateRouteWrite(write, true)

			// Then
			if err == nil {
				t.Fatal("credential rejected by runtime was accepted by Admin")
			}
		})
	}
}
