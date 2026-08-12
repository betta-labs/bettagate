package auth

import (
	"strings"
	"testing"
)

func TestGenerateAPIKey(t *testing.T) {
	prefix := "sk-betta-test"
	rawKey, keyHash, maskedKey, err := GenerateAPIKey(prefix)
	if err != nil {
		t.Fatalf("failed to generate API key: %v", err)
	}

	if !strings.HasPrefix(rawKey, prefix) {
		t.Errorf("expected rawKey to start with %s, got %s", prefix, rawKey)
	}

	if len(keyHash) != 64 {
		t.Errorf("expected SHA-256 hex string length 64, got %d", len(keyHash))
	}

	if !strings.Contains(maskedKey, "****") {
		t.Errorf("expected masked key to contain ****, got %s", maskedKey)
	}
}

func TestConstantTimeCompareHash(t *testing.T) {
	key1 := "sk-betta-live-1234567890abcdef"
	key2 := "sk-betta-live-1234567890abcdef"
	key3 := "sk-betta-live-0000000000ffffff"

	hash1 := HashAPIKey(key1)
	hash2 := HashAPIKey(key2)
	hash3 := HashAPIKey(key3)

	if !CompareHash(hash1, hash2) {
		t.Errorf("expected CompareHash to return true for identical hashes")
	}

	if CompareHash(hash1, hash3) {
		t.Errorf("expected CompareHash to return false for different hashes")
	}

	if CompareHash(hash1, "") {
		t.Errorf("expected CompareHash to return false for empty hash")
	}
}

func TestMaskAPIKey(t *testing.T) {
	key := "sk-betta-live-8f92a1b2c3d4e5f67890"
	masked := MaskAPIKey(key)

	if strings.Contains(masked, "8f92a1b2c3d4e5f6") {
		t.Fatalf("MaskAPIKey leaked inner raw secret payload: %s", masked)
	}

	if !strings.HasPrefix(masked, "sk-betta-live-****-") {
		t.Errorf("expected masked key format sk-betta-live-****-..., got %s", masked)
	}

	if !strings.HasSuffix(masked, "7890") {
		t.Errorf("expected masked key suffix 7890, got %s", masked)
	}
}

func TestValidateKeyFormat(t *testing.T) {
	if err := ValidateKeyFormat("sk-betta-live-123456789"); err != nil {
		t.Errorf("expected valid key format, got error: %v", err)
	}

	if err := ValidateKeyFormat(""); err != ErrAPIKeyEmpty {
		t.Errorf("expected ErrAPIKeyEmpty, got %v", err)
	}

	if err := ValidateKeyFormat("invalid-key-prefix"); err != ErrInvalidAPIKeyFormat {
		t.Errorf("expected ErrInvalidAPIKeyFormat for missing sk- prefix, got %v", err)
	}

	if err := ValidateKeyFormat("sk-short"); err != ErrInvalidAPIKeyFormat {
		t.Errorf("expected ErrInvalidAPIKeyFormat for short key, got %v", err)
	}
}
