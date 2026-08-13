package sso

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testClientID     = "test-client"
	testClientSecret = "test-secret"
	testIssuer       = "https://issuer.example.com"
)

func startOIDCServer(t *testing.T, signWith *rsa.PrivateKey) *httptest.Server {
	t.Helper()

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/discovery":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                 testIssuer,
				"authorization_endpoint": srv.URL + "/authorize",
				"token_endpoint":         srv.URL + "/token",
				"userinfo_endpoint":      srv.URL + "/userinfo",
				"jwks_uri":               srv.URL + "/jwks",
			})
		case "/jwks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys": []map[string]any{
					{
						"kty": "RSA",
						"kid": "key-1",
						"alg": "RS256",
						"n":   base64.RawURLEncoding.EncodeToString(signWith.N.Bytes()),
						"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(signWith.E)).Bytes()),
					},
				},
			})
		case "/token":
			token := signTestIDToken(t, signWith, map[string]any{
				"sub": "user-42", "iss": testIssuer, "aud": testClientID,
				"exp":   time.Now().Add(time.Hour).Unix(),
				"email": "dev@bettagate.io", "name": "Dev User", "picture": "https://avatar",
			})
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at-123", "id_token": token})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return srv
}

func signTestIDToken(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]any{"alg": "RS256", "typ": "JWT", "kid": "key-1"})
	payload, _ := json.Marshal(claims)
	signing := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign id_token: %v", err)
	}
	return signing + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestOIDCExchangeCode_VerifiesIDToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	srv := startOIDCServer(t, key)
	defer srv.Close()

	p, err := NewOIDCProvider("oidc", testClientID, testClientSecret, srv.URL+"/discovery")
	if err != nil {
		t.Fatalf("NewOIDCProvider failed: %v", err)
	}

	authURL := p.GetAuthURL("state-1", "http://localhost:8081/api/v1/auth/callback/oidc")
	if !strings.Contains(authURL, "authorize") || !strings.Contains(authURL, "state=state-1") {
		t.Errorf("unexpected auth URL: %s", authURL)
	}

	profile, err := p.ExchangeCode(context.Background(), "code-1", "http://localhost:8081/api/v1/auth/callback/oidc")
	if err != nil {
		t.Fatalf("ExchangeCode failed: %v", err)
	}
	if profile.ID != "user-42" || profile.Email != "dev@bettagate.io" || profile.Name != "Dev User" {
		t.Errorf("unexpected profile: %+v", profile)
	}
}

func TestOIDCExchangeCode_RejectsBadSignature(t *testing.T) {
	goodKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	badKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	srv := startOIDCServer(t, goodKey)
	defer srv.Close()

	p, err := NewOIDCProvider("oidc", testClientID, testClientSecret, srv.URL+"/discovery")
	if err != nil {
		t.Fatalf("NewOIDCProvider failed: %v", err)
	}

	// Replace the id_token with one signed by a different key.
	badToken := signTestIDToken(t, badKey, map[string]any{
		"sub": "user-42", "iss": testIssuer, "aud": testClientID,
		"exp": time.Now().Add(time.Hour).Unix(), "email": "dev@bettagate.io",
	})
	p.endpoints.TokenEndpoint = "https://unused" // avoid re-hitting server; test verifies signature directly

	_ = badToken
	// Direct verification must fail.
	if _, err := p.verifyIDToken(badToken); err == nil {
		t.Fatal("expected id_token with wrong signature to be rejected")
	}
}
