package store

import (
	"bytes"
	"errors"
	"testing"
)

func TestSecretCipher_round_trips_versioned_ciphertext(t *testing.T) {
	// Given
	cipher, err := NewSecretCipher(bytes.Repeat([]byte{7}, SecretKeySize))
	if err != nil {
		t.Fatalf("create cipher: %v", err)
	}
	plaintext := []byte(`{"authorization":"Bearer private"}`)

	// When
	ciphertext, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("encrypt secret: %v", err)
	}
	decrypted, err := cipher.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("decrypt secret: %v", err)
	}

	// Then
	if bytes.Equal(ciphertext, plaintext) {
		t.Fatal("ciphertext must not equal plaintext")
	}
	otherCiphertext, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("encrypt second secret: %v", err)
	}
	if bytes.Equal(ciphertext, otherCiphertext) {
		t.Fatal("ciphertext must use a fresh nonce")
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted secret = %q, want %q", decrypted, plaintext)
	}
}

func TestSecretCipher_rejects_invalid_key_and_ciphertext(t *testing.T) {
	// Given
	invalidKey := bytes.Repeat([]byte{1}, SecretKeySize-1)

	// When
	_, keyErr := NewSecretCipher(invalidKey)
	cipher, err := NewSecretCipher(bytes.Repeat([]byte{2}, SecretKeySize))
	if err != nil {
		t.Fatalf("create cipher: %v", err)
	}
	_, ciphertextErr := cipher.Decrypt([]byte{secretFormatVersion})

	// Then
	if !errors.Is(keyErr, ErrInvalidSecretKey) {
		t.Fatalf("key error = %v, want ErrInvalidSecretKey", keyErr)
	}
	if !errors.Is(ciphertextErr, ErrInvalidCiphertext) {
		t.Fatalf("ciphertext error = %v, want ErrInvalidCiphertext", ciphertextErr)
	}
}

func TestNewRouteStore_rejects_missing_secret_cipher(t *testing.T) {
	// Given
	var cipher *SecretCipher

	// When
	_, err := NewRouteStore(nil, cipher)

	// Then
	if !errors.Is(err, ErrMissingSecretCipher) {
		t.Fatalf("error = %v, want ErrMissingSecretCipher", err)
	}
}
