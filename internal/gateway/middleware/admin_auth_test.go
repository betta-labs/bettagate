package middleware

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestRequireAdminMutation(t *testing.T) {
	okHandler := func() http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	}
	mw := RequireAdminMutation(okHandler())

	run := func(method, role string) int {
		req := httptest.NewRequest(method, "/api/v1/providers", nil)
		ctx := req.Context()
		if role != "" {
			ctx = WithAdminContext(ctx, "user-1", role)
		}
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req.WithContext(ctx))
		return rec.Code
	}

	if code := run(http.MethodGet, "viewer"); code != http.StatusOK {
		t.Errorf("viewer GET: expected 200, got %d", code)
	}
	if code := run(http.MethodGet, "admin"); code != http.StatusOK {
		t.Errorf("admin GET: expected 200, got %d", code)
	}
	if code := run(http.MethodPost, "viewer"); code != http.StatusForbidden {
		t.Errorf("viewer POST: expected 403, got %d", code)
	}
	if code := run(http.MethodDelete, "viewer"); code != http.StatusForbidden {
		t.Errorf("viewer DELETE: expected 403, got %d", code)
	}
	if code := run(http.MethodPost, "admin"); code != http.StatusOK {
		t.Errorf("admin POST: expected 200, got %d", code)
	}
	for _, allowedRole := range []string{"team_leader", "member", "user"} {
		if code := run(http.MethodPost, allowedRole); code != http.StatusOK {
			t.Errorf("%s POST: expected 200, got %d", allowedRole, code)
		}
	}
	// Unauthenticated (no role in context) must not mutate either.
	if code := run(http.MethodPut, ""); code != http.StatusForbidden {
		t.Errorf("unauthenticated PUT: expected 403, got %d", code)
	}
}

func TestAdminAuth_OrgMembershipScoping(t *testing.T) {
	secret := "master-secret-32bytes!"

	mw := AdminAuthMiddleware(AdminAuthConfig{
		MasterSecret: secret,
		OrgLookup: func(_ context.Context, userID string) ([]OrgMembership, error) {
			switch userID {
			case "org-user":
				return []OrgMembership{{OrgID: "org-a", Role: "admin"}}, nil
			case "org-admin-user":
				return []OrgMembership{{OrgID: "org-a", Role: "org_admin"}, {OrgID: "org-c", Role: "member"}}, nil
			}
			return nil, nil
		},
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgs, all := AdminOrgAccess(r.Context())
		if all {
			_, _ = w.Write([]byte("all"))
			return
		}
		_, _ = fmt.Fprintf(w, "%s:%v:%v:%v:%v",
			strings.Join(orgs, ","),
			OrgAllowed(r.Context(), "org-a"),
			OrgAllowed(r.Context(), "org-b"),
			OrgCanWrite(r.Context(), "org-a"),
			OrgCanWrite(r.Context(), "org-b"),
		)
	}))

	// Org-scoped user (role "user") sees only its member organizations.
	token, err := sso.GenerateJWT("org-user", "user@bettagate.io", "Org User", "user", secret, time.Hour)
	if err != nil {
		t.Fatalf("generate jwt: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	req.AddCookie(&http.Cookie{Name: "bg_session", Value: token})
	mw.ServeHTTP(rec, req)
	if body := rec.Body.String(); body != "org-a:true:false:true:false" {
		t.Errorf("org-scoped access mismatch, got %q", body)
	}

	// Platform admin sees all organizations.
	adminToken, err := sso.GenerateJWT("admin-user", "admin@bettagate.io", "Admin", "admin", secret, time.Hour)
	if err != nil {
		t.Fatalf("generate jwt: %v", err)
	}
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
	req2.AddCookie(&http.Cookie{Name: "bg_session", Value: adminToken})
	mw.ServeHTTP(rec2, req2)
	if body := rec2.Body.String(); body != "all" {
		t.Errorf("admin access mismatch, got %q", body)
	}

	// org_admin satisfies OrgCanWrite for org-a, whereas member on org-c is read-only.
	orgAdminCtx := WithAdminOrgAccess(context.Background(), []string{"org-a", "org-c"}, false)
	orgAdminCtx = WithAdminOrgRoles(orgAdminCtx, map[string]string{"org-a": "org_admin", "org-c": "member"})
	if !OrgCanWrite(orgAdminCtx, "org-a") {
		t.Error("expected org_admin on org-a to satisfy OrgCanWrite")
	}
	if OrgCanWrite(orgAdminCtx, "org-c") {
		t.Error("expected member on org-c NOT to satisfy OrgCanWrite")
	}
}

func TestOrgAllowed_FailsClosedWithoutContext(t *testing.T) {
	if OrgAllowed(context.Background(), "org-a") {
		t.Error("expected OrgAllowed to fail closed without admin context")
	}
	if OrgCanWrite(context.Background(), "org-a") {
		t.Error("expected OrgCanWrite to fail closed without admin context")
	}
}
