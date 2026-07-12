package authn

import (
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
