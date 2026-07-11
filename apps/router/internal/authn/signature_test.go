package authn

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"testing"
)

func TestVerifyJWT_acceptsJOSEPSSSaltLength(t *testing.T) {
	// Given
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	token := parsedJWT{header: jwtHeader{Algorithm: "PS256"}, signingInput: "header.payload"}
	digest, err := tokenDigest(token.header.Algorithm, []byte(token.signingInput))
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	token.signature, err = rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, digest, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	// When
	err = verifyJWT(token, verificationKey{algorithm: "PS256", key: &privateKey.PublicKey})

	// Then
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
}

func TestVerifyJWT_rejectsNonJOSEPSSSaltLength(t *testing.T) {
	// Given
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	token := parsedJWT{header: jwtHeader{Algorithm: "PS256"}, signingInput: "header.payload"}
	digest, err := tokenDigest(token.header.Algorithm, []byte(token.signingInput))
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	token.signature, err = rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, digest, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthAuto})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	// When
	err = verifyJWT(token, verificationKey{algorithm: "PS256", key: &privateKey.PublicKey})

	// Then
	if err == nil {
		t.Fatal("expected non-JOSE PSS salt length rejection")
	}
}
