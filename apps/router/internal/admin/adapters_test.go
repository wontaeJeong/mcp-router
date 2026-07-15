package admin

import (
	"reflect"
	"testing"
	"time"

	"mcp-router/apps/router/internal/routing"
)

func TestAdminRouteToRoutingRoute_projects_safe_fields(t *testing.T) {
	// Given
	adminRoute := Route{
		ID:               "route-id",
		Slug:             "weather",
		DisplayName:      "Weather",
		Description:      "Weather tools",
		UpstreamURL:      "https://weather.example.test/mcp",
		UpstreamAuthMode: routing.UpstreamAuthStaticHeaders,
		SecretConfigured: true,
		Enabled:          true,
		RequestTimeout:   15 * time.Second,
		Version:          7,
		CreatedAt:        time.Unix(1, 0),
		UpdatedAt:        time.Unix(2, 0),
	}

	// When
	got := adminRouteToRoutingRoute(adminRoute)

	// Then
	want := routing.Route{
		ID:               "route-id",
		Slug:             "weather",
		DisplayName:      "Weather",
		Description:      "Weather tools",
		UpstreamURL:      "https://weather.example.test/mcp",
		UpstreamAuthMode: routing.UpstreamAuthStaticHeaders,
		Enabled:          true,
		RequestTimeout:   15 * time.Second,
		Version:          7,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("routing route = %#v, want %#v", got, want)
	}
}

func TestAdminRouteToRoutingRoute_preserves_zero_values(t *testing.T) {
	// Given
	adminRoute := Route{}

	// When
	got := adminRouteToRoutingRoute(adminRoute)

	// Then
	if !reflect.DeepEqual(got, routing.Route{}) {
		t.Fatalf("routing route = %#v, want zero value", got)
	}
}
