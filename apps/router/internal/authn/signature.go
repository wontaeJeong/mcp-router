package authn

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"math/big"
	"strings"
)

func verifyJWT(token parsedJWT, key verificationKey) error {
	if key.algorithm != "" && key.algorithm != token.header.Algorithm {
		return errors.New("JWK algorithm mismatch")
	}
	digest, err := tokenDigest(token.header.Algorithm, []byte(token.signingInput))
	if err != nil {
		return err
	}
	switch publicKey := key.key.(type) {
	case *rsa.PublicKey:
		return verifyRSA(token.header.Algorithm, publicKey, digest, token.signature)
	case *ecdsa.PublicKey:
		return verifyECDSA(token.header.Algorithm, publicKey, digest, token.signature)
	case ed25519.PublicKey:
		if token.header.Algorithm != "EdDSA" || !ed25519.Verify(publicKey, []byte(token.signingInput), token.signature) {
			return errors.New("invalid EdDSA signature")
		}
		return nil
	default:
		return errors.New("unsupported verification key")
	}
}

func verifyRSA(algorithm string, publicKey *rsa.PublicKey, digest []byte, signature []byte) error {
	if !strings.HasPrefix(algorithm, "RS") && !strings.HasPrefix(algorithm, "PS") {
		return errors.New("RSA key used with a non-RSA algorithm")
	}
	hash, err := algorithmHash(algorithm)
	if err != nil {
		return err
	}
	if strings.HasPrefix(algorithm, "PS") {
		return rsa.VerifyPSS(publicKey, hash, digest, signature, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: hash})
	}
	return rsa.VerifyPKCS1v15(publicKey, hash, digest, signature)
}

func verifyECDSA(algorithm string, publicKey *ecdsa.PublicKey, digest []byte, signature []byte) error {
	coordinateSize := (publicKey.Curve.Params().BitSize + 7) / 8
	expectedCurveSize := map[string]int{"ES256": 256, "ES384": 384, "ES512": 521}[algorithm]
	if expectedCurveSize == 0 || publicKey.Curve.Params().BitSize != expectedCurveSize || len(signature) != coordinateSize*2 {
		return errors.New("invalid ECDSA signature")
	}
	r := new(big.Int).SetBytes(signature[:coordinateSize])
	s := new(big.Int).SetBytes(signature[coordinateSize:])
	if !ecdsa.Verify(publicKey, digest, r, s) {
		return errors.New("invalid ECDSA signature")
	}
	return nil
}

func tokenDigest(algorithm string, payload []byte) ([]byte, error) {
	if algorithm == "EdDSA" {
		return nil, nil
	}
	hash, err := algorithmHash(algorithm)
	if err != nil {
		return nil, err
	}
	return hashBytes(hash, payload), nil
}

func algorithmHash(algorithm string) (crypto.Hash, error) {
	switch algorithm {
	case "RS256", "PS256", "ES256":
		return crypto.SHA256, nil
	case "RS384", "PS384", "ES384":
		return crypto.SHA384, nil
	case "RS512", "PS512", "ES512":
		return crypto.SHA512, nil
	default:
		return 0, errors.New("unsupported algorithm")
	}
}

func hashBytes(hash crypto.Hash, payload []byte) []byte {
	switch hash {
	case crypto.SHA256:
		digest := sha256.Sum256(payload)
		return digest[:]
	case crypto.SHA384:
		digest := sha512.Sum384(payload)
		return digest[:]
	case crypto.SHA512:
		digest := sha512.Sum512(payload)
		return digest[:]
	default:
		return nil
	}
}

func supportedAlgorithm(algorithm string) bool {
	return algorithm == "EdDSA" || algorithm == "RS256" || algorithm == "RS384" || algorithm == "RS512" || algorithm == "PS256" || algorithm == "PS384" || algorithm == "PS512" || algorithm == "ES256" || algorithm == "ES384" || algorithm == "ES512"
}
