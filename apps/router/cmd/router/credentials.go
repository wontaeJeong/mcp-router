package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"mcp-router/apps/router/internal/proxy"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/store"
)

var ErrInvalidRouteSecret = errors.New("invalid route secret")

type credentialProvider struct{ cipher *store.SecretCipher }

type bearerSecret struct {
	BearerToken string `json:"bearerToken"`
}

type headersSecret struct {
	Headers map[string]string `json:"headers"`
}

func newCredentialProvider(cipher *store.SecretCipher) credentialProvider {
	return credentialProvider{cipher: cipher}
}

func (provider credentialProvider) Credentials(_ context.Context, route routing.Route) (proxy.Credentials, error) {
	if provider.cipher == nil || len(route.EncryptedSecret) == 0 {
		return proxy.Credentials{}, ErrInvalidRouteSecret
	}
	plaintext, err := provider.cipher.Decrypt(route.EncryptedSecret)
	if err != nil {
		return proxy.Credentials{}, fmt.Errorf("decrypt route secret: %w", err)
	}
	switch route.UpstreamAuthMode {
	case routing.UpstreamAuthStaticBearer:
		return decodeBearerSecret(plaintext)
	case routing.UpstreamAuthStaticHeaders:
		return decodeHeadersSecret(plaintext)
	case routing.UpstreamAuthNone:
		return proxy.Credentials{}, nil
	default:
		return proxy.Credentials{}, ErrInvalidRouteSecret
	}
}

func decodeBearerSecret(plaintext []byte) (proxy.Credentials, error) {
	var secret bearerSecret
	if err := json.Unmarshal(plaintext, &secret); err != nil || secret.BearerToken == "" {
		return proxy.Credentials{}, ErrInvalidRouteSecret
	}
	return proxy.Credentials{BearerToken: secret.BearerToken}, nil
}

func decodeHeadersSecret(plaintext []byte) (proxy.Credentials, error) {
	var secret headersSecret
	if err := json.Unmarshal(plaintext, &secret); err != nil || len(secret.Headers) == 0 {
		return proxy.Credentials{}, ErrInvalidRouteSecret
	}
	headers := make(http.Header, len(secret.Headers))
	for name, value := range secret.Headers {
		if name == "" || value == "" {
			return proxy.Credentials{}, ErrInvalidRouteSecret
		}
		headers.Set(name, value)
	}
	return proxy.Credentials{Headers: headers}, nil
}
