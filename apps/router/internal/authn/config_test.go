package authn

import (
	"testing"
	"time"
)

func TestParseConfig_reads_OIDC_environment(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER":             "https://issuer.example/realms/router",
		"OIDC_ALLOWED_AUDIENCES":  "mcp-client, inspector",
		"OIDC_ALLOWED_ALGORITHMS": "RS256, ES256",
		"OIDC_LOGIN_ID_CLAIM":     "preferred_username",
		"OIDC_GROUPS_CLAIM":       "roles",
		"OIDC_CLOCK_SKEW":         "45s",
		"OIDC_MAX_TOKEN_AGE":      "20m",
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
	if config.LoginIDClaim != "preferred_username" || config.GroupsClaim != "roles" {
		t.Fatalf("unexpected claim configuration: %#v", config)
	}
	if config.ClockSkew != 45*time.Second || config.MaxTokenAge != 20*time.Minute {
		t.Fatalf("unexpected durations: skew=%s max_age=%s", config.ClockSkew, config.MaxTokenAge)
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

func TestParseConfig_allowsHTTPIssuer_onlyForLocalHostAndLocalDomain(t *testing.T) {
	// Given
	environment := map[string]string{
		"OIDC_ISSUER": "http://keycloak:8080/realms/local", "OIDC_ALLOWED_AUDIENCES": "mcp-client",
		"OIDC_ALLOWED_ALGORITHMS": "RS256", "OIDC_LOGIN_ID_CLAIM": "loginid", "OIDC_GROUPS_CLAIM": "groups",
		"OIDC_CLOCK_SKEW": "30s", "OIDC_MAX_TOKEN_AGE": "15m",
	}

	// When
	config, localErr := ParseConfig(func(name string) string { return environment[name] })
	environment["OIDC_ISSUER"] = "http://keycloak.localhost:8180/realms/local"
	configLocalDomain, localDomainErr := ParseConfig(func(name string) string { return environment[name] })
	environment["OIDC_ISSUER"] = "http://issuer.example/realms/production"
	_, productionErr := ParseConfig(func(name string) string { return environment[name] })

	// Then
	if productionErr == nil {
		t.Fatal("expected production HTTP issuer rejection")
	}
	if localErr != nil || config.Issuer != "http://keycloak:8080/realms/local" {
		t.Fatalf("local config = %#v, error = %v", config, localErr)
	}
	if localDomainErr != nil || configLocalDomain.Issuer != "http://keycloak.localhost:8180/realms/local" {
		t.Fatalf("local-domain config = %#v, error = %v", configLocalDomain, localDomainErr)
	}
}
