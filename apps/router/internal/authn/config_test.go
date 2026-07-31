package authn

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestParseConfig_reads_OIDC_environment(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER":                 "https://issuer.example/realms/router",
		"OIDC_ALLOWED_AUDIENCES":      "mcp-client, inspector",
		"OIDC_ALLOWED_ALGORITHMS":     "RS256, ES256",
		"OIDC_LOGIN_ID_CLAIM":         "preferred_username",
		"OIDC_GROUPS_CLAIM":           "roles",
		"OIDC_ROLES_CLAIM":            "realm_access.roles",
		"OIDC_REWRITE_ALLOWED_CLAIMS": "department, realm_access.roles",
		"OIDC_REWRITE_DENIED_CLAIMS":  "session_state",
		"OIDC_CLOCK_SKEW":             "45s",
		"OIDC_MAX_TOKEN_AGE":          "20m",
	}

	// When
	config, err := ParseConfig(func(name string) string { return environment[name] })

	// Then
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	if config.Issuer != environment["OIDC_ISSUER"] || len(config.AllowedAudiences) != 2 || len(config.AllowedAlgorithms) != 2 {
		t.Fatalf("unexpected config: %#v", config)
	}
	if config.LoginIDClaim != "preferred_username" || config.GroupsClaim != "roles" || config.RolesClaim != "realm_access.roles" {
		t.Fatalf("unexpected claim configuration: %#v", config)
	}
	if len(config.RewriteAllowedClaims) != 2 || len(config.RewriteDeniedClaims) != 10 {
		t.Fatalf("unexpected rewrite claim policy: %#v", config)
	}
	if config.ClockSkew != 45*time.Second || config.MaxTokenAge != 20*time.Minute {
		t.Fatalf("unexpected durations: skew=%s max_age=%s", config.ClockSkew, config.MaxTokenAge)
	}
}

func TestParseConfig_rejects_allow_all_outside_local_profile(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER": "https://issuer.example", "OIDC_ALLOWED_AUDIENCES": "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS": "RS256", "OIDC_LOGIN_ID_CLAIM": "loginid", "OIDC_GROUPS_CLAIM": "groups", "OIDC_ROLES_CLAIM": "roles",
		"OIDC_CLOCK_SKEW": "30s", "OIDC_MAX_TOKEN_AGE": "15m", "OIDC_REWRITE_ALLOW_ALL_CLAIMS": "true",
	}

	// When
	_, productionErr := ParseConfig(func(name string) string { return environment[name] })
	environment["MCP_ROUTER_LOCAL_PROFILE"] = "true"
	_, localErr := ParseConfig(func(name string) string { return environment[name] })

	// Then
	if productionErr == nil {
		t.Fatal("expected production allow-all rejection")
	}
	if localErr != nil {
		t.Fatalf("local allow-all config: %v", localErr)
	}
}

func TestParseConfig_rejects_malformed_nested_claim_paths(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER": "https://issuer.example", "OIDC_ALLOWED_AUDIENCES": "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS": "RS256", "OIDC_LOGIN_ID_CLAIM": "loginid", "OIDC_GROUPS_CLAIM": "groups", "OIDC_ROLES_CLAIM": "roles",
		"OIDC_CLOCK_SKEW": "30s", "OIDC_MAX_TOKEN_AGE": "15m", "OIDC_REWRITE_ALLOWED_CLAIMS": "realm_access..roles",
	}

	// When
	_, err := ParseConfig(func(name string) string { return environment[name] })

	// Then
	if err == nil {
		t.Fatal("expected malformed claim path rejection")
	}
}

func TestParseConfig_rejects_unsupported_algorithm(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER":             "https://issuer.example",
		"OIDC_ALLOWED_AUDIENCES":  "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS": "none",
		"OIDC_LOGIN_ID_CLAIM":     "loginid",
		"OIDC_GROUPS_CLAIM":       "groups",
		"OIDC_CLOCK_SKEW":         "30s",
		"OIDC_MAX_TOKEN_AGE":      "15m",
	}

	// When
	_, err := ParseConfig(func(name string) string { return environment[name] })

	// Then
	if err == nil {
		t.Fatal("expected unsupported algorithm error")
	}
}

func TestParseConfig_allowsHTTPIssuer_onlyForLocalHost(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER": "http://localhost:8080/realms/local", "OIDC_ALLOWED_AUDIENCES": "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS": "RS256", "OIDC_LOGIN_ID_CLAIM": "loginid", "OIDC_GROUPS_CLAIM": "groups",
		"OIDC_CLOCK_SKEW": "30s", "OIDC_MAX_TOKEN_AGE": "15m",
	}

	// When
	config, localErr := ParseConfig(func(name string) string { return environment[name] })
	environment["OIDC_ISSUER"] = "http://issuer.example/realms/production"
	_, productionErr := ParseConfig(func(name string) string { return environment[name] })

	// Then
	if productionErr == nil {
		t.Fatal("expected production HTTP issuer rejection")
	}
	if localErr != nil || config.Issuer != "http://localhost:8080/realms/local" {
		t.Fatalf("local config = %#v, error = %v", config, localErr)
	}
}

func TestParseConfig_allows_compose_localhost_subdomain_but_rejects_dotted_public_HTTP_hosts(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ALLOWED_AUDIENCES": "mcp-client", "OIDC_ALLOWED_ALGORITHMS": "RS256",
		"OIDC_LOGIN_ID_CLAIM": "loginid", "OIDC_GROUPS_CLAIM": "groups",
		"OIDC_CLOCK_SKEW": "30s", "OIDC_MAX_TOKEN_AGE": "15m",
	}
	tests := []struct {
		name   string
		issuer string
		valid  bool
	}{
		{name: "compose keycloak localhost", issuer: "http://keycloak.localhost:8180/realms/mcp-router-local", valid: true},
		{name: "loopback IP", issuer: "http://127.0.0.1:8180/realms/local", valid: true},
		{name: "public dotted hostname", issuer: "http://issuer.example/realms/production", valid: false},
		{name: "arbitrary single label hostname", issuer: "http://arbitrary-host/realms/router", valid: false},
		{name: "private non-loopback IP", issuer: "http://192.168.1.10/realms/router", valid: false},
		{name: "public IP", issuer: "http://198.51.100.10/realms/router", valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			environment["OIDC_ISSUER"] = test.issuer
			_, err := ParseConfig(func(name string) string { return environment[name] })

			// Then
			if (err == nil) != test.valid {
				t.Fatalf("issuer %q valid = %t, error = %v", test.issuer, test.valid, err)
			}
		})
	}
}

func TestParseConfig_allows_exact_cluster_local_HTTP_issuer_only_in_local_profile(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ALLOWED_AUDIENCES":  "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS": "RS256",
		"OIDC_LOGIN_ID_CLAIM":     "loginid",
		"OIDC_GROUPS_CLAIM":       "groups",
		"OIDC_CLOCK_SKEW":         "30s",
		"OIDC_MAX_TOKEN_AGE":      "15m",
	}
	tests := []struct {
		name         string
		issuer       string
		localProfile string
		valid        bool
	}{
		{name: "exact issuer in local profile", issuer: "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local", localProfile: "true", valid: true},
		{name: "exact issuer in default profile", issuer: "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local", valid: false},
		{name: "arbitrary service in namespace", issuer: "http://other.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local", localProfile: "true", valid: false},
		{name: "wrong namespace", issuer: "http://keycloak.default.svc.cluster.local:8080/realms/mcp-router-local", localProfile: "true", valid: false},
		{name: "wrong realm", issuer: "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/other", localProfile: "true", valid: false},
		{name: "wrong port", issuer: "http://keycloak.mcp-router-e2e.svc.cluster.local:8081/realms/mcp-router-local", localProfile: "true", valid: false},
		{name: "external HTTP issuer", issuer: "http://issuer.example/realms/mcp-router-local", localProfile: "true", valid: false},
		{name: "userinfo", issuer: "http://user@keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local", localProfile: "true", valid: false},
		{name: "query", issuer: "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local?tenant=e2e", localProfile: "true", valid: false},
		{name: "fragment", issuer: "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local#e2e", localProfile: "true", valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			environment["OIDC_ISSUER"] = test.issuer
			environment["MCP_ROUTER_LOCAL_PROFILE"] = test.localProfile
			_, err := ParseConfig(func(name string) string { return environment[name] })

			// Then
			if (err == nil) != test.valid {
				t.Fatalf("issuer %q with local profile %q valid = %t, error = %v", test.issuer, test.localProfile, test.valid, err)
			}
		})
	}
}

func TestOIDCIDTokenValidator_allows_cluster_local_HTTP_fetches_only_for_exact_host(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER":              localE2EIssuer,
		"OIDC_ALLOWED_AUDIENCES":   "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS":  "RS256",
		"OIDC_LOGIN_ID_CLAIM":      "loginid",
		"OIDC_GROUPS_CLAIM":        "groups",
		"OIDC_CLOCK_SKEW":          "30s",
		"OIDC_MAX_TOKEN_AGE":       "15m",
		"MCP_ROUTER_LOCAL_PROFILE": "true",
	}
	config, err := ParseConfig(func(name string) string { return environment[name] })
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	validator, err := NewOIDCIDTokenValidator(config, WithHTTPPolicy(testHTTPPolicy{client: &http.Client{}}))
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	tests := []struct {
		name    string
		address string
		valid   bool
	}{
		{name: "exact host JWKS", address: "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local/protocol/openid-connect/certs", valid: true},
		{name: "arbitrary service", address: "http://other.mcp-router-e2e.svc.cluster.local:8080/keys", valid: false},
		{name: "wrong namespace", address: "http://keycloak.default.svc.cluster.local:8080/keys", valid: false},
		{name: "wrong port", address: "http://keycloak.mcp-router-e2e.svc.cluster.local:8081/keys", valid: false},
		{name: "external host", address: "http://issuer.example/keys", valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			err := validator.validateFetchURL(context.Background(), test.address)

			// Then
			if (err == nil) != test.valid {
				t.Fatalf("fetch URL %q valid = %t, error = %v", test.address, test.valid, err)
			}
		})
	}
}

func TestNewOIDCIDTokenValidator_rejects_cluster_local_HTTP_issuer_without_local_profile(t *testing.T) {
	// Given
	config := Config{
		Issuer:            localE2EIssuer,
		AllowedAudiences:  []string{"mcp-client"},
		AllowedAlgorithms: []string{"RS256"},
		LoginIDClaim:      "loginid",
		GroupsClaim:       "groups",
		ClockSkew:         30 * time.Second,
		MaxTokenAge:       15 * time.Minute,
	}

	// When
	_, err := NewOIDCIDTokenValidator(config)

	// Then
	if err == nil {
		t.Fatal("expected cluster-local HTTP issuer rejection without local profile")
	}
}
