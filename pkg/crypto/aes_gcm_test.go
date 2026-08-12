package crypto

import (
	"bytes"
	"testing"
)

func TestAESGCMRoundtrip(t *testing.T) {
	secret := "master-secret-key-32-bytes-test"
	plaintext := []byte("sk-proj-super-secret-openai-api-key-1234567890")

	ciphertext, err := Encrypt(plaintext, secret)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	if ciphertext == "" {
		t.Fatalf("expected non-empty ciphertext hex")
	}

	decrypted, err := Decrypt(ciphertext, secret)
	if err != nil {
		t.Fatalf("failed to decrypt: %v", err)
	}

	if !bytes.Equal(plaintext, decrypted) {
		t.Errorf("decrypted payload mismatch. Got %s, want %s", string(decrypted), string(plaintext))
	}
}

func TestWrongSecretDecryptionFailure(t *testing.T) {
	secret1 := "master-secret-key-1111111111111"
	secret2 := "master-secret-key-2222222222222"
	plaintext := []byte("secret_data")

	ciphertext, err := Encrypt(plaintext, secret1)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	_, err = Decrypt(ciphertext, secret2)
	if err == nil {
		t.Fatalf("expected decryption failure with wrong secret, but succeeded")
	}
}

func TestTamperedCiphertextFailure(t *testing.T) {
	secret := "master-secret-key-32-bytes-test"
	plaintext := []byte("secret_data")

	ciphertext, err := Encrypt(plaintext, secret)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	// Tamper last byte of ciphertext
	tamperedBytes := []byte(ciphertext)
	if tamperedBytes[len(tamperedBytes)-1] == 'a' {
		tamperedBytes[len(tamperedBytes)-1] = 'b'
	} else {
		tamperedBytes[len(tamperedBytes)-1] = 'a'
	}

	_, err = Decrypt(string(tamperedBytes), secret)
	if err == nil {
		t.Fatalf("expected decryption error on tampered ciphertext, got nil")
	}
}

func TestEmptySecretValidation(t *testing.T) {
	_, err := Encrypt([]byte("data"), "")
	if err != ErrInvalidSecret {
		t.Errorf("expected ErrInvalidSecret for empty secret, got %v", err)
	}

	_, err = Decrypt("123456", "")
	if err != ErrInvalidSecret {
		t.Errorf("expected ErrInvalidSecret for empty secret, got %v", err)
	}
}
