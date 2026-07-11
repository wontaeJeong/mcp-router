package authn

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"
)

type oidcFake struct {
	server *httptest.Server
	issuer string

	mu              sync.Mutex
	keys            map[string]*rsa.PrivateKey
	fetches         int
	discoveryExtras map[string]any
	jwksURL         string
}

func newOIDCFake(t *testing.T) *oidcFake {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	fixture := &oidcFake{keys: map[string]*rsa.PrivateKey{"primary": privateKey}}
	fixture.server = httptest.NewServer(http.HandlerFunc(fixture.handle))
	fixture.issuer = fixture.server.URL
	t.Cleanup(fixture.server.Close)
	return fixture
}

func newTestValidator(t *testing.T, fixture *oidcFake, now time.Time) *OIDCIDTokenValidator {
	t.Helper()
	validator, err := NewOIDCIDTokenValidator(Config{
		Issuer:            fixture.issuer,
		AllowedAudiences:  []string{"mcp-client"},
		AllowedAlgorithms: []string{"RS256"},
		LoginIDClaim:      "loginid",
		GroupsClaim:       "groups",
		ClockSkew:         30 * time.Second,
		MaxTokenAge:       15 * time.Minute,
	}, WithClock(func() time.Time { return now }), WithHTTPPolicy(testHTTPPolicy{client: fixture.server.Client()}))
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	return validator
}

type testHTTPPolicy struct {
	client   *http.Client
	validate func(*url.URL) error
}

func (policy testHTTPPolicy) ValidateURL(_ context.Context, target *url.URL) error {
	if policy.validate != nil {
		return policy.validate(target)
	}
	return nil
}

func (policy testHTTPPolicy) HTTPClient(time.Duration) *http.Client { return policy.client }

func (fixture *oidcFake) handle(response http.ResponseWriter, request *http.Request) {
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	switch request.URL.Path {
	case "/.well-known/openid-configuration":
		jwksURL := fixture.jwksURL
		if jwksURL == "" {
			jwksURL = fixture.issuer + "/keys"
		}
		metadata := map[string]any{"issuer": fixture.issuer, "jwks_uri": jwksURL}
		maps.Copy(metadata, fixture.discoveryExtras)
		writeJSON(response, metadata)
	case "/keys":
		fixture.fetches++
		keys := make([]map[string]string, 0, len(fixture.keys))
		for keyID, privateKey := range fixture.keys {
			keys = append(keys, rsaJWK(keyID, &privateKey.PublicKey))
		}
		writeJSON(response, map[string]any{"keys": keys})
	default:
		http.NotFound(response, request)
	}
}

func (fixture *oidcFake) signedToken(t *testing.T, keyID string, overrides map[string]any) string {
	return fixture.signedTokenWithAlgorithm(t, keyID, "RS256", overrides)
}

func (fixture *oidcFake) signedTokenWithAlgorithm(t *testing.T, keyID string, algorithm string, overrides map[string]any) string {
	t.Helper()
	fixture.mu.Lock()
	privateKey := fixture.keys[keyID]
	issuer := fixture.issuer
	fixture.mu.Unlock()
	if privateKey == nil {
		t.Fatalf("missing signing key %q", keyID)
	}
	claims := map[string]any{
		"iss":     issuer,
		"sub":     "subject-1",
		"aud":     "mcp-client",
		"loginid": "alice",
		"groups":  []string{"operators", "developers"},
		"exp":     time.Date(2026, time.January, 1, 12, 5, 0, 0, time.UTC).Unix(),
		"nbf":     time.Date(2026, time.January, 1, 11, 55, 0, 0, time.UTC).Unix(),
		"iat":     time.Date(2026, time.January, 1, 11, 59, 0, 0, time.UTC).Unix(),
	}
	maps.Copy(claims, overrides)
	headerBytes, err := json.Marshal(map[string]string{"alg": algorithm, "kid": keyID})
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	claimBytes, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerBytes) + "." + base64.RawURLEncoding.EncodeToString(claimBytes)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func (fixture *oidcFake) rotateKey(t *testing.T, keyID string) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rotated signing key: %v", err)
	}
	fixture.mu.Lock()
	fixture.keys = map[string]*rsa.PrivateKey{keyID: privateKey}
	fixture.mu.Unlock()
}

func (fixture *oidcFake) jwksCalls() int {
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	return fixture.fetches
}

func rsaJWK(keyID string, publicKey *rsa.PublicKey) map[string]string {
	return map[string]string{
		"kid": keyID,
		"kty": "RSA",
		"alg": "RS256",
		"n":   base64.RawURLEncoding.EncodeToString(publicKey.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(publicKey.E)).Bytes()),
	}
}

func writeJSON(response http.ResponseWriter, value any) {
	response.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(response).Encode(value); err != nil {
		panic(err)
	}
}
