package authn

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"time"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/security"
)

var ErrInvalidToken = errors.New("invalid OIDC ID token")

const jwksCacheTTL = 5 * time.Minute
const jwksRefreshCooldown = 5 * time.Second

type HTTPPolicy interface {
	security.UpstreamPolicy
	HTTPClient(timeout time.Duration) *http.Client
}

// OIDCIDTokenValidator validates externally issued OIDC ID tokens.
type OIDCIDTokenValidator struct {
	config     Config
	algorithms map[string]struct{}
	client     *http.Client
	policy     HTTPPolicy
	now        func() time.Time

	mu          sync.Mutex
	keys        map[string]verificationKey
	expiresAt   time.Time
	nextRefresh time.Time
	refreshing  chan struct{}
}

// Option changes a validator dependency for controlled integration or tests.
type Option func(*OIDCIDTokenValidator)

// WithHTTPPolicy supplies the SSRF policy used for discovery and JWKS retrieval.
func WithHTTPPolicy(policy HTTPPolicy) Option {
	return func(validator *OIDCIDTokenValidator) {
		if policy != nil {
			validator.policy = policy
		}
	}
}

// WithClock supplies the token-validation clock.
func WithClock(now func() time.Time) Option {
	return func(validator *OIDCIDTokenValidator) {
		if now != nil {
			validator.now = now
		}
	}
}

// NewOIDCIDTokenValidator creates an ID token validator from parsed configuration.
func NewOIDCIDTokenValidator(config Config, options ...Option) (*OIDCIDTokenValidator, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}
	validator := &OIDCIDTokenValidator{
		config:     config,
		algorithms: algorithmSet(config.AllowedAlgorithms),
		policy:     security.NewPolicy(security.Config{}),
		now:        time.Now,
		keys:       map[string]verificationKey{},
	}
	for _, option := range options {
		option(validator)
	}
	validator.client = validator.policy.HTTPClient(10 * time.Second)
	validator.client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return validator, nil
}

func (validator *OIDCIDTokenValidator) validateFetchURL(ctx context.Context, address string) error {
	target, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("parse URL: %w", err)
	}
	if target.Scheme != "https" {
		issuer, err := url.Parse(validator.config.Issuer)
		if err != nil || issuer.Scheme != "http" || !isLocalIssuer(issuer) || !isLocalIssuer(target) {
			return errors.New("insecure OIDC URL")
		}
	}
	if err := validator.policy.ValidateURL(ctx, target); err != nil {
		return fmt.Errorf("validate URL: %w", err)
	}
	return nil
}

// Validate verifies a signed OIDC ID token and returns a trusted identity.
func (validator *OIDCIDTokenValidator) Validate(ctx context.Context, rawToken string) (*identity.Identity, error) {
	token, err := parseJWT(rawToken)
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", ErrInvalidToken)
	}
	if _, allowed := validator.algorithms[token.header.Algorithm]; !allowed {
		return nil, fmt.Errorf("algorithm: %w", ErrInvalidToken)
	}
	key, err := validator.keyFor(ctx, token.header.KeyID)
	if err != nil {
		return nil, fmt.Errorf("signing key: %w", ErrInvalidToken)
	}
	if err := verifyJWT(token, key); err != nil {
		return nil, fmt.Errorf("signature: %w", ErrInvalidToken)
	}
	claims, err := parseClaims(token.payload, validator.config)
	if err != nil {
		return nil, fmt.Errorf("claims: %w", ErrInvalidToken)
	}
	if err := validator.validateClaims(claims); err != nil {
		return nil, fmt.Errorf("claims: %w", ErrInvalidToken)
	}
	principal := identity.ProjectForRewrite(identity.Identity{
		Subject:  claims.subject,
		Issuer:   claims.issuer,
		Audience: claimAt(claims.raw, "aud"),
		LoginID:  claims.loginID,
		Username: claims.username,
		Email:    claims.email,
		Groups:   append([]string(nil), claims.groups...),
		Roles:    append([]string(nil), claims.roles...),
		Claims:   claims.raw,
	}, validator.config.RewriteAllowedClaims, validator.config.RewriteDeniedClaims, validator.config.RewriteAllowAllClaims)
	return &principal, nil
}

func (validator *OIDCIDTokenValidator) validateClaims(claims oidcClaims) error {
	if claims.issuer != validator.config.Issuer || claims.subject == "" || claims.loginID == "" {
		return ErrInvalidToken
	}
	if !containsAudience(validator.config.AllowedAudiences, claims.audiences) {
		return ErrInvalidToken
	}
	if len(claims.audiences) > 1 && (claims.authorizedParty == "" || !contains(validator.config.AllowedAudiences, claims.authorizedParty) || !contains(claims.audiences, claims.authorizedParty)) {
		return ErrInvalidToken
	}
	if claims.authorizedParty != "" && !contains(validator.config.AllowedAudiences, claims.authorizedParty) {
		return ErrInvalidToken
	}
	now := validator.now()
	if !now.Before(claims.expiresAt.Add(validator.config.ClockSkew)) || now.Add(validator.config.ClockSkew).Before(claims.notBefore) || now.Add(validator.config.ClockSkew).Before(claims.issuedAt) {
		return ErrInvalidToken
	}
	if now.Sub(claims.issuedAt) > validator.config.MaxTokenAge+validator.config.ClockSkew {
		return ErrInvalidToken
	}
	return nil
}

func algorithmSet(algorithms []string) map[string]struct{} {
	set := make(map[string]struct{}, len(algorithms))
	for _, algorithm := range algorithms {
		set[algorithm] = struct{}{}
	}
	return set
}

func containsAudience(allowed []string, audiences []string) bool {
	for _, audience := range audiences {
		if contains(allowed, audience) {
			return true
		}
	}
	return false
}

func contains(values []string, target string) bool {
	return slices.Contains(values, target)
}
