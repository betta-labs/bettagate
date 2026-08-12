package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

var (
	ErrInvalidSecret     = errors.New("crypto: master secret must not be empty")
	ErrInvalidCiphertext = errors.New("crypto: invalid or corrupted ciphertext")
	ErrDecryptionFailed  = errors.New("crypto: decryption failed (wrong key or tampered payload)")
)

// deriveKey derives a deterministic 32-byte (256-bit) AES key from an arbitrary secret string using SHA-256.
func deriveKey(secret string) []byte {
	hash := sha256.Sum256([]byte(secret))
	return hash[:]
}

// Encrypt encrypts plaintext using AES-256-GCM authenticated encryption with the provided masterSecret.
// Returns a hex-encoded string containing [12-byte Nonce + Ciphertext + Tag].
func Encrypt(plaintext []byte, masterSecret string) (string, error) {
	if masterSecret == "" {
		return "", ErrInvalidSecret
	}

	key := deriveKey(masterSecret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to create GCM cipher mode: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("crypto: failed to generate random nonce: %w", err)
	}

	// Seal appends the ciphertext and tag to nonce
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return hex.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a hex-encoded ciphertext using AES-256-GCM and the provided masterSecret.
func Decrypt(ciphertextHex string, masterSecret string) ([]byte, error) {
	if masterSecret == "" {
		return nil, ErrInvalidSecret
	}

	data, err := hex.DecodeString(ciphertextHex)
	if err != nil || len(data) == 0 {
		return nil, ErrInvalidCiphertext
	}

	key := deriveKey(masterSecret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("crypto: failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: failed to create GCM cipher mode: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, ErrInvalidCiphertext
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}
