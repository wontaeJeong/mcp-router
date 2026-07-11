package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

const (
	SecretKeySize       = 32
	secretFormatVersion = 1
)

var (
	ErrInvalidSecretKey  = errors.New("store: secret key must be 32 bytes")
	ErrInvalidCiphertext = errors.New("store: invalid encrypted secret")
)

type SecretCipher struct {
	aead cipher.AEAD
}

func NewSecretCipher(key []byte) (*SecretCipher, error) {
	if len(key) != SecretKeySize {
		return nil, ErrInvalidSecretKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create AES-GCM cipher: %w", err)
	}
	return &SecretCipher{aead: aead}, nil
}

func NewSecretCipherFromBase64(encoded string) (*SecretCipher, error) {
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode secret key: %w", ErrInvalidSecretKey)
	}
	return NewSecretCipher(key)
}

func (cipher *SecretCipher) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, cipher.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate encryption nonce: %w", err)
	}
	ciphertext := cipher.aead.Seal(nil, nonce, plaintext, nil)
	encoded := make([]byte, 1+len(nonce)+len(ciphertext))
	encoded[0] = secretFormatVersion
	copy(encoded[1:], nonce)
	copy(encoded[1+len(nonce):], ciphertext)
	return encoded, nil
}

func (cipher *SecretCipher) Decrypt(encoded []byte) ([]byte, error) {
	nonceSize := cipher.aead.NonceSize()
	if len(encoded) < 1+nonceSize+cipher.aead.Overhead() || encoded[0] != secretFormatVersion {
		return nil, ErrInvalidCiphertext
	}
	plaintext, err := cipher.aead.Open(nil, encoded[1:1+nonceSize], encoded[1+nonceSize:], nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt secret: %w", ErrInvalidCiphertext)
	}
	return plaintext, nil
}
