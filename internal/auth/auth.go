package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidAPIKeyFormat = errors.New("auth: invalid API key format")
	ErrAPIKeyEmpty         = errors.New("auth: API key cannot be empty")
)

const DefaultKeyPrefix = "sk-betta-live"

// GenerateAPIKey creates a new cryptographically secure API Key with specified prefix, returning:
// 1. rawKey: Full API key to display ONCE to user (e.g. sk-betta-live-8f92a1...)
// 2. keyHash: SHA-256 hash string for database storage
// 3. maskedKey: Redacted mask for UI display (e.g. sk-betta-live-****-8f92)
func GenerateAPIKey(prefix string) (rawKey, keyHash, maskedKey string, err error) {
	if prefix == "" {
		prefix = DefaultKeyPrefix
	}
	prefix = strings.TrimSuffix(prefix, "-")

	bytes := make([]byte, 24) // 192 bits of entropy
	if _, err := rand.Read(bytes); err != nil {
		return "", "", "", fmt.Errorf("auth: failed to generate random bytes: %w", err)
	}

	randomPart := hex.EncodeToString(bytes)
	rawKey = prefix + "-" + randomPart
	keyHash = HashAPIKey(rawKey)
	maskedKey = MaskAPIKey(rawKey)

	return rawKey, keyHash, maskedKey, nil
}

// HashAPIKey computes the SHA-256 hex string of the raw API key.
func HashAPIKey(key string) string {
	if key == "" {
		return ""
	}
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

// CompareHash compares two API Key hashes in constant time to eliminate timing side-channel attacks.
func CompareHash(hashA, hashB string) bool {
	if hashA == "" || hashB == "" {
		return false
	}
	if len(hashA) != len(hashB) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(hashA), []byte(hashB)) == 1
}

// MaskAPIKey masks an API key for safe UI display and log auditing.
// Example: "sk-betta-live-8f92a1b2c3d4e5f6" -> "sk-betta-live-****-e5f6"
func MaskAPIKey(key string) string {
	if len(key) == 0 {
		return ""
	}

	if len(key) <= 12 {
		return "****"
	}

	parts := strings.Split(key, "-")
	if len(parts) >= 3 {
		prefixPart := strings.Join(parts[:len(parts)-1], "-")
		last4 := key[len(key)-4:]
		return prefixPart + "-****-" + last4
	}

	return key[:4] + "...****..." + key[len(key)-4:]
}

// ValidateKeyFormat checks if the provided raw key string follows basic API Key format requirements.
func ValidateKeyFormat(key string) error {
	if strings.TrimSpace(key) == "" {
		return ErrAPIKeyEmpty
	}
	if !strings.HasPrefix(key, "sk-") {
		return ErrInvalidAPIKeyFormat
	}
	if len(key) < 16 {
		return ErrInvalidAPIKeyFormat
	}
	return nil
}
