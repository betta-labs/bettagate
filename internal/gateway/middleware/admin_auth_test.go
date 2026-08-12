package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/betta-labs/bettagate/internal/auth/sso"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := AdminUserIDFromContext(r.Context())
		role := AdminRoleFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(uid + ":" + role))
	})
}

func TestAdminAuth_DevBypass(t *testing.T) {
	mw := AdminAuthMiddleware(AdminAuthConfig{DevBypass: true})(okHandler())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("dev bypass: expected 200, got %d", rec.Code)
	}
}

func TestAdminAuth_UnauthenticatedRejected(t *testing.T) {
	mw := AdminAuthMiddleware(AdminAuthConfig{MasterSecret: "secret"})(okHandler())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no creds: expected 401, got %d", rec.Code)
	}
}

func TestAdminAuth_BearerTokenAccepted(t *testing.T) {
	mw := AdminAuthMiddleware(AdminAuthConfig{AdminToken: "super-secret-token"})(okHandler())

	// Wrong token rejected
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	req.Header.Set("Authorization", "Bearer wrong-token")
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong bearer: expected 401, got %d", rec.Code)
	}

	// Correct token accepted, identity injected
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	req.Header.Set("Authorization", "Bearer super-secret-token")
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("correct bearer: expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "admin-token:admin" {
		t.Errorf("expected identity admin-token:admin, got %q", body)
	}
}

func TestAdminAuth_SessionCookieAccepted(t *testing.T) {
	secret := "master-secret-32bytes!"
	mw := AdminAuthMiddleware(AdminAuthConfig{MasterSecret: secret})(okHandler())

	// Generate a real SSO session JWT
	token, err := sso.GenerateJWT("user-123", "dev@bettagate.io", "Dev", "admin", secret, time.Hour)
	if err != nil {
		t.Fatalf("generate jwt: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	req.AddCookie(&http.Cookie{Name: "bg_session", Value: token})
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("valid cookie: expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "user-123:admin" {
		t.Errorf("expected identity user-123:admin, got %q", body)
	}
}

func TestAdminAuth_ExpiredCookieRejected(t *testing.T) {
	secret := "master-secret-32bytes!"
	mw := AdminAuthMiddleware(AdminAuthConfig{MasterSecret: secret})(okHandler())

	// Expired JWT (TTL in the past)
	token, _ := sso.GenerateJWT("user-123", "dev@bettagate.io", "Dev", "admin", secret, -1*time.Hour)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	req.AddCookie(&http.Cookie{Name: "bg_session", Value: token})
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired cookie: expected 401, got %d", rec.Code)
	}
}

func TestBearerTokenParsing(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"", ""},
		{"Bearer abc123", "abc123"},
		{"bearer abc123", "abc123"},   // case-insensitive scheme
		{"Bearer  abc123 ", "abc123"}, // extra spaces trimmed
		{"Basic abc123", ""},          // wrong scheme
		{"Bearer", ""},                // no token
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.header != "" {
			req.Header.Set("Authorization", c.header)
		}
		if got := bearerToken(req); got != c.want {
			t.Errorf("bearerToken(%q) = %q, want %q", c.header, got, c.want)
		}
	}
}
