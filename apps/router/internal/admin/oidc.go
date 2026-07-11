package admin

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var (
	ErrOIDCExchange = errors.New("admin: OIDC exchange failed")
	ErrOIDCNonce    = errors.New("admin: OIDC nonce mismatch")
	ErrNotAdmin     = errors.New("admin: OIDC identity is not an administrator")
)

const (
	maxIdentityValueLength = 512
	maxAdminGroups         = 128
	maxAdminGroupLength    = 256
)

type OIDCClient interface {
	AuthorizationURL(state OIDCState) string
	Exchange(ctx context.Context, code string, verifier string) (OIDCClaims, error)
}

type OIDCClaims struct {
	Subject string
	Nonce   string
	Values  map[string]json.RawMessage
}

type GoOIDCClient struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewGoOIDCClient(ctx context.Context, config OIDCConfig) (*GoOIDCClient, error) {
	if !config.Valid() {
		return nil, ErrInvalidOIDCConfig
	}
	provider, err := oidc.NewProvider(ctx, config.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover admin OIDC provider: %w", err)
	}
	return &GoOIDCClient{
		oauth: oauth2.Config{ClientID: config.ClientID, ClientSecret: config.ClientSecret, Endpoint: provider.Endpoint(),
			RedirectURL: config.RedirectURL, Scopes: []string{oidc.ScopeOpenID}},
		verifier: provider.Verifier(&oidc.Config{ClientID: config.ClientID}),
	}, nil
}

func (client *GoOIDCClient) AuthorizationURL(state OIDCState) string {
	return client.oauth.AuthCodeURL(state.State, oauth2.S256ChallengeOption(state.Verifier), oidc.Nonce(state.Nonce))
}

func (client *GoOIDCClient) Exchange(ctx context.Context, code string, verifier string) (OIDCClaims, error) {
	token, err := client.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return OIDCClaims{}, fmt.Errorf("%w: %v", ErrOIDCExchange, err)
	}
	rawToken, ok := token.Extra("id_token").(string)
	if !ok || rawToken == "" {
		return OIDCClaims{}, ErrOIDCExchange
	}
	verified, err := client.verifier.Verify(ctx, rawToken)
	if err != nil {
		return OIDCClaims{}, fmt.Errorf("verify admin ID token: %w", err)
	}
	values := make(map[string]json.RawMessage)
	if err := verified.Claims(&values); err != nil {
		return OIDCClaims{}, fmt.Errorf("read admin ID token claims: %w", err)
	}
	return OIDCClaims{Subject: verified.Subject, Nonce: verified.Nonce, Values: values}, nil
}

func adminIdentity(config OIDCConfig, claims OIDCClaims, state OIDCState) (AdminIdentity, error) {
	if claims.Subject == "" || subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(state.Nonce)) != 1 {
		return AdminIdentity{}, ErrOIDCNonce
	}
	loginID, err := stringClaim(claims.Values, config.LoginIDClaim)
	if err != nil {
		return AdminIdentity{}, err
	}
	groups, err := groupsClaim(claims.Values, config.GroupsClaim)
	if err != nil {
		return AdminIdentity{}, err
	}
	if !hasAllowedGroup(groups, config.AllowedGroups) {
		return AdminIdentity{}, ErrNotAdmin
	}
	if len(claims.Subject) > maxIdentityValueLength || len(loginID) > maxIdentityValueLength || len(groups) > maxAdminGroups {
		return AdminIdentity{}, ErrOIDCExchange
	}
	for _, group := range groups {
		if group == "" || len(group) > maxAdminGroupLength {
			return AdminIdentity{}, ErrOIDCExchange
		}
	}
	return AdminIdentity{Subject: claims.Subject, LoginID: loginID, Groups: groups}, nil
}

type AdminIdentity struct {
	Subject string
	LoginID string
	Groups  []string
}

func stringClaim(values map[string]json.RawMessage, name string) (string, error) {
	var value string
	if raw, ok := values[name]; !ok || json.Unmarshal(raw, &value) != nil || value == "" {
		return "", ErrOIDCExchange
	}
	return value, nil
}

func groupsClaim(values map[string]json.RawMessage, name string) ([]string, error) {
	raw, ok := values[name]
	if !ok {
		return nil, ErrOIDCExchange
	}
	var groups []string
	if err := json.Unmarshal(raw, &groups); err == nil && len(groups) > 0 {
		return groups, nil
	}
	var group string
	if err := json.Unmarshal(raw, &group); err == nil && group != "" {
		return []string{group}, nil
	}
	return nil, ErrOIDCExchange
}

func hasAllowedGroup(groups []string, allowed []string) bool {
	for _, group := range groups {
		for _, permitted := range allowed {
			if subtle.ConstantTimeCompare([]byte(group), []byte(permitted)) == 1 {
				return true
			}
		}
	}
	return false
}
