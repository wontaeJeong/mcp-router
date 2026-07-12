package authn

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"
)

var ErrInvalidConfig = errors.New("invalid OIDC configuration")

// Config defines the OIDC ID token validation boundary.
type Config struct {
	Issuer            string
	AllowedAudiences  []string
	AllowedAlgorithms []string
	LoginIDClaim      string
	GroupsClaim       string
	ClockSkew         time.Duration
	MaxTokenAge       time.Duration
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
	config := Config{
		Issuer:            lookup("OIDC_ISSUER"),
		AllowedAudiences:  commaSeparated(lookup("OIDC_ALLOWED_AUDIENCES")),
		AllowedAlgorithms: commaSeparated(lookup("OIDC_ALLOWED_ALGORITHMS")),
		LoginIDClaim:      strings.TrimSpace(lookup("OIDC_LOGIN_ID_CLAIM")),
		GroupsClaim:       strings.TrimSpace(lookup("OIDC_GROUPS_CLAIM")),
		ClockSkew:         clockSkew,
		MaxTokenAge:       maxTokenAge,
	}
	if err := config.validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config Config) validate() error {
	issuer, err := url.Parse(config.Issuer)
	if err != nil || (issuer.Scheme != "https" && !(issuer.Scheme == "http" && isLocalIssuer(issuer))) || issuer.Host == "" || issuer.User != nil || issuer.RawQuery != "" || issuer.Fragment != "" {
		return fmt.Errorf("OIDC_ISSUER: %w", ErrInvalidConfig)
	}
	if len(config.AllowedAudiences) == 0 || len(config.AllowedAlgorithms) == 0 || config.LoginIDClaim == "" || config.GroupsClaim == "" || config.MaxTokenAge <= 0 || config.ClockSkew < 0 {
		return ErrInvalidConfig
	}
	for _, algorithm := range config.AllowedAlgorithms {
		if !supportedAlgorithm(algorithm) {
			return fmt.Errorf("OIDC_ALLOWED_ALGORITHMS: %w", ErrInvalidConfig)
		}
	}
	return nil
}

func isLocalIssuer(issuer *url.URL) bool {
	host := strings.TrimSuffix(strings.ToLower(issuer.Hostname()), ".")
	if address, err := netip.ParseAddr(host); err == nil {
		return address.IsLoopback()
	}
	return host == "localhost" || strings.HasSuffix(host, ".localhost") || (host != "" && !strings.Contains(host, "."))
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
