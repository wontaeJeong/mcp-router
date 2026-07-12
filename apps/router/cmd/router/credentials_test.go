package main

import (
	"context"
	"testing"

	"mcp-router/apps/router/internal/proxy"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/store"
)

func TestCredentialProvider_decryptsStaticBearerSecret(t *testing.T) {
	// Given
	cipher, err := store.NewSecretCipher(make([]byte, store.SecretKeySize))
	if err != nil {
		t.Fatalf("create secret cipher: %v", err)
	}
	ciphertext, err := cipher.Encrypt([]byte(`{"bearerToken":"upstream-token"}`))
	if err != nil {
		t.Fatalf("encrypt secret: %v", err)
	}
	provider := newCredentialProvider(cipher)

	// When
	credentials, err := provider.Credentials(context.Background(), routing.Route{
		UpstreamAuthMode: routing.UpstreamAuthStaticBearer,
		EncryptedSecret:  ciphertext,
	})

	// Then
	if err != nil {
		t.Fatalf("load credentials: %v", err)
	}
	if credentials.BearerToken != "upstream-token" {
		t.Fatalf("expected decrypted bearer token, got %q", credentials.BearerToken)
	}
	if credentials.Headers != nil {
		t.Fatalf("expected no static headers, got %v", credentials.Headers)
	}
}

var _ proxy.CredentialProvider = credentialProvider{}
