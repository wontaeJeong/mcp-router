package admin

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

var ErrInvalidOIDCConfig = errors.New("admin: invalid OIDC configuration")

type OIDCConfig struct {
	Issuer        string
	ClientID      string
	ClientSecret  string
	RedirectURL   string
	AllowedGroups []string
	GroupsClaim   string
	LoginIDClaim  string
}

func OIDCConfigFromEnv(getenv func(string) string) OIDCConfig {
	return OIDCConfig{
		Issuer: getenv("ADMIN_OIDC_ISSUER"), ClientID: getenv("ADMIN_OIDC_CLIENT_ID"),
		ClientSecret: getenv("ADMIN_OIDC_CLIENT_SECRET"), RedirectURL: getenv("ADMIN_OIDC_REDIRECT_URL"),
		AllowedGroups: splitCSV(getenv("ADMIN_ALLOWED_GROUPS")), GroupsClaim: valueOr(getenv("ADMIN_GROUPS_CLAIM"), "groups"),
		LoginIDClaim: valueOr(getenv("ADMIN_LOGIN_ID_CLAIM"), "preferred_username"),
	}
}

func (config OIDCConfig) Valid() bool {
	issuer, issuerErr := url.ParseRequestURI(config.Issuer)
	redirect, redirectErr := url.ParseRequestURI(config.RedirectURL)
	if issuerErr != nil || redirectErr != nil || issuer == nil || redirect == nil {
		return false
	}
	secure := issuer.Scheme == "https" && redirect.Scheme == "https"
	redirectIP := net.ParseIP(redirect.Hostname())
	localRedirect := strings.EqualFold(redirect.Hostname(), "localhost") || (redirectIP != nil && redirectIP.IsLoopback())
	localHTTP := issuer.Scheme == "http" && redirect.Scheme == "http" && localRedirect
	return (secure || localHTTP) && issuer.Host != "" &&
		redirect.Host != "" && config.ClientID != "" && config.ClientSecret != "" &&
		config.GroupsClaim != "" && config.LoginIDClaim != "" && len(config.AllowedGroups) > 0
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func valueOr(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
