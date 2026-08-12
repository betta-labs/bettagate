package sso

import (
	"testing"
	"time"
)

func TestJWT_GenerateAndValidate(t *testing.T) {
	secret := "test-master-secret-key-32bytes!"
	token, err := GenerateJWT("user-123", "admin@bettagate.io", "Admin", "admin", secret, 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	claims, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("failed to validate JWT: %v", err)
	}

	if claims.Sub != "user-123" || claims.Email != "admin@bettagate.io" || claims.Role != "admin" {
		t.Errorf("unexpected claims payload: %+v", claims)
	}
}

func TestJWT_ExpiredToken(t *testing.T) {
	secret := "test-master-secret-key-32bytes!"
	token, err := GenerateJWT("user-123", "admin@bettagate.io", "Admin", "admin", secret, -1*time.Second)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	_, err = ValidateJWT(token, secret)
	if err == nil {
		t.Errorf("expected error for expired token, got nil")
	}
}
