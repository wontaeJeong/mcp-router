package authn

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
)

type jsonWebKey struct {
	KeyID     string `json:"kid"`
	KeyType   string `json:"kty"`
	Algorithm string `json:"alg"`
	Use       string `json:"use"`
	Modulus   string `json:"n"`
	Exponent  string `json:"e"`
	Curve     string `json:"crv"`
	X         string `json:"x"`
	Y         string `json:"y"`
}

type verificationKey struct {
	algorithm string
	key       crypto.PublicKey
}

func parseJWKS(document jwksDocument) (map[string]verificationKey, error) {
	keys := make(map[string]verificationKey, len(document.Keys))
	for _, rawKey := range document.Keys {
		var key jsonWebKey
		if err := json.Unmarshal(rawKey, &key); err != nil {
			return nil, err
		}
		if key.Use != "" && key.Use != "sig" {
			continue
		}
		if key.KeyID == "" {
			return nil, errors.New("JWKS key missing ID")
		}
		parsed, err := parseJWK(key)
		if err != nil {
			return nil, err
		}
		if _, exists := keys[key.KeyID]; exists {
			return nil, errors.New("duplicate JWKS key ID")
		}
		keys[key.KeyID] = parsed
	}
	if len(keys) == 0 {
		return nil, errors.New("JWKS has no signature keys")
	}
	return keys, nil
}

func parseJWK(jwk jsonWebKey) (verificationKey, error) {
	switch jwk.KeyType {
	case "RSA":
		return parseRSAJWK(jwk)
	case "EC":
		return parseECJWK(jwk)
	case "OKP":
		return parseOKPJWK(jwk)
	default:
		return verificationKey{}, errors.New("unsupported JWK type")
	}
}

func parseRSAJWK(jwk jsonWebKey) (verificationKey, error) {
	modulus, err := base64.RawURLEncoding.DecodeString(jwk.Modulus)
	if err != nil {
		return verificationKey{}, err
	}
	exponent, err := base64.RawURLEncoding.DecodeString(jwk.Exponent)
	if err != nil {
		return verificationKey{}, err
	}
	e := new(big.Int).SetBytes(exponent)
	if len(modulus) == 0 || !e.IsInt64() || e.Int64() < 3 || e.Bit(0) == 0 {
		return verificationKey{}, errors.New("invalid RSA key")
	}
	return verificationKey{algorithm: jwk.Algorithm, key: &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(e.Int64())}}, nil
}

func parseECJWK(jwk jsonWebKey) (verificationKey, error) {
	curve := map[string]elliptic.Curve{"P-256": elliptic.P256(), "P-384": elliptic.P384(), "P-521": elliptic.P521()}[jwk.Curve]
	if curve == nil {
		return verificationKey{}, errors.New("unsupported EC curve")
	}
	x, err := base64.RawURLEncoding.DecodeString(jwk.X)
	if err != nil {
		return verificationKey{}, err
	}
	y, err := base64.RawURLEncoding.DecodeString(jwk.Y)
	if err != nil {
		return verificationKey{}, err
	}
	coordinateSize := (curve.Params().BitSize + 7) / 8
	if len(x) > coordinateSize || len(y) > coordinateSize {
		return verificationKey{}, errors.New("invalid EC key")
	}
	encoded := make([]byte, 1+coordinateSize*2)
	encoded[0] = 4
	copy(encoded[1+coordinateSize-len(x):1+coordinateSize], x)
	copy(encoded[1+coordinateSize*2-len(y):], y)
	curveOID := map[string]asn1.ObjectIdentifier{
		"P-256": {1, 2, 840, 10045, 3, 1, 7},
		"P-384": {1, 3, 132, 0, 34},
		"P-521": {1, 3, 132, 0, 35},
	}[jwk.Curve]
	curveParameters, err := asn1.Marshal(curveOID)
	if err != nil {
		return verificationKey{}, err
	}
	der, err := asn1.Marshal(struct {
		Algorithm pkix.AlgorithmIdentifier
		PublicKey asn1.BitString
	}{
		Algorithm: pkix.AlgorithmIdentifier{
			Algorithm:  asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1},
			Parameters: asn1.RawValue{FullBytes: curveParameters},
		},
		PublicKey: asn1.BitString{Bytes: encoded, BitLength: len(encoded) * 8},
	})
	if err != nil {
		return verificationKey{}, err
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return verificationKey{}, errors.New("invalid EC key")
	}
	publicKey, ok := parsed.(*ecdsa.PublicKey)
	if !ok {
		return verificationKey{}, errors.New("invalid EC key")
	}
	return verificationKey{algorithm: jwk.Algorithm, key: publicKey}, nil
}

func parseOKPJWK(jwk jsonWebKey) (verificationKey, error) {
	if jwk.Curve != "Ed25519" {
		return verificationKey{}, errors.New("unsupported OKP curve")
	}
	key, err := base64.RawURLEncoding.DecodeString(jwk.X)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return verificationKey{}, errors.New("invalid Ed25519 key")
	}
	return verificationKey{algorithm: jwk.Algorithm, key: ed25519.PublicKey(key)}, nil
}
