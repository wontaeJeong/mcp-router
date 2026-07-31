package authn

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidConfig = errors.New("invalid OIDC configuration")

const localE2EIssuer = "http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local"
const localE2EIssuerAuthority = "keycloak.mcp-router-e2e.svc.cluster.local:8080"

// Config defines the OIDC ID token validation boundary.
type Config struct {
	Issuer                string
	AllowedAudiences      []string
	AllowedAlgorithms     []string
	LoginIDClaim          string
	GroupsClaim           string
	RolesClaim            string
	RewriteAllowedClaims  []string
	RewriteDeniedClaims   []string
	RewriteAllowAllClaims bool
	ClockSkew             time.Duration
	MaxTokenAge           time.Duration
	localProfile          bool
}

// LoadConfig reads the MCP token-validation configuration from the environment.
func LoadConfig() (Config, error) {
	return ParseConfig(os.Getenv)
}

// ParseConfig parses the supported OIDC environment values.
func ParseConfig(lookup func(string) string) (Config, error) {
	clockSkew, err := time.ParseDuration(lookup("OIDC_CLOCK_SKEW"))
	if err != nil || clockSkew < 0 {
		return Config{}, fmt.Errorf("OIDC_CLOCK_SKEW: %w", ErrInvalidConfig)
	}
	maxTokenAge, err := time.ParseDuration(lookup("OIDC_MAX_TOKEN_AGE"))
	if err != nil || maxTokenAge <= 0 {
		return Config{}, fmt.Errorf("OIDC_MAX_TOKEN_AGE: %w", ErrInvalidConfig)
	}
	allowAllClaims, err := strconv.ParseBool(strings.TrimSpace(lookup("OIDC_REWRITE_ALLOW_ALL_CLAIMS")))
	if lookup("OIDC_REWRITE_ALLOW_ALL_CLAIMS") == "" {
		allowAllClaims = false
		err = nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("OIDC_REWRITE_ALLOW_ALL_CLAIMS: %w", ErrInvalidConfig)
	}
	localProfile, err := strconv.ParseBool(strings.TrimSpace(lookup("MCP_ROUTER_LOCAL_PROFILE")))
	if lookup("MCP_ROUTER_LOCAL_PROFILE") == "" {
		localProfile = false
		err = nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("MCP_ROUTER_LOCAL_PROFILE: %w", ErrInvalidConfig)
	}
	config := Config{
		Issuer:                lookup("OIDC_ISSUER"),
		AllowedAudiences:      commaSeparated(lookup("OIDC_ALLOWED_AUDIENCES")),
		AllowedAlgorithms:     commaSeparated(lookup("OIDC_ALLOWED_ALGORITHMS")),
		LoginIDClaim:          strings.TrimSpace(lookup("OIDC_LOGIN_ID_CLAIM")),
		GroupsClaim:           strings.TrimSpace(lookup("OIDC_GROUPS_CLAIM")),
		RolesClaim:            claimName(lookup("OIDC_ROLES_CLAIM"), "roles"),
		RewriteAllowedClaims:  commaSeparated(lookup("OIDC_REWRITE_ALLOWED_CLAIMS")),
		RewriteDeniedClaims:   append(defaultDeniedClaims(), commaSeparated(lookup("OIDC_REWRITE_DENIED_CLAIMS"))...),
		RewriteAllowAllClaims: allowAllClaims,
		ClockSkew:             clockSkew,
		MaxTokenAge:           maxTokenAge,
		localProfile:          localProfile,
	}
	if config.RewriteAllowAllClaims && !localProfile {
		return Config{}, fmt.Errorf("OIDC_REWRITE_ALLOW_ALL_CLAIMS: %w", ErrInvalidConfig)
	}
	if err := config.validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config Config) validate() error {
	issuer, err := url.Parse(config.Issuer)
	if err != nil || issuer.Host == "" || issuer.User != nil || issuer.RawQuery != "" || issuer.Fragment != "" {
		return fmt.Errorf("OIDC_ISSUER: %w", ErrInvalidConfig)
	}
	httpIssuerAllowed := issuer.Scheme == "http" && (isLoopbackIssuer(issuer) || config.localProfile && config.Issuer == localE2EIssuer)
	if issuer.Scheme != "https" && !httpIssuerAllowed {
		return fmt.Errorf("OIDC_ISSUER: %w", ErrInvalidConfig)
	}
	if len(config.AllowedAudiences) == 0 || len(config.AllowedAlgorithms) == 0 || config.LoginIDClaim == "" || config.GroupsClaim == "" || config.MaxTokenAge <= 0 || config.ClockSkew < 0 {
		return ErrInvalidConfig
	}
	rolesClaim := config.RolesClaim
	if rolesClaim == "" {
		rolesClaim = "roles"
	}
	for _, path := range append(append([]string{config.LoginIDClaim, config.GroupsClaim, rolesClaim}, config.RewriteAllowedClaims...), config.RewriteDeniedClaims...) {
		if !validClaimPath(path) {
			return fmt.Errorf("OIDC claim path: %w", ErrInvalidConfig)
		}
	}
	for _, algorithm := range config.AllowedAlgorithms {
		if !supportedAlgorithm(algorithm) {
			return fmt.Errorf("OIDC_ALLOWED_ALGORITHMS: %w", ErrInvalidConfig)
		}
	}
	return nil
}

func claimName(value string, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

func defaultDeniedClaims() []string {
	return []string{"nonce", "at_hash", "c_hash", "sid", "jti", "auth_time", "session_state", "acr", "amr"}
}

func isLocalIssuer(issuer *url.URL) bool {
	return isLoopbackIssuer(issuer) || issuer.Host == localE2EIssuerAuthority
}

func isLoopbackIssuer(issuer *url.URL) bool {
	host := strings.TrimSuffix(strings.ToLower(issuer.Hostname()), ".")
	if address, err := netip.ParseAddr(host); err == nil {
		return address.IsLoopback()
	}
	return host == "localhost" || strings.HasSuffix(host, ".localhost")
}

func commaSeparated(value string) []string {
	var values []string
	for item := range strings.SplitSeq(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}
