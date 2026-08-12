package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/auth/sso"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

const (
	ContextKeyAdminUserID contextKey = "admin_user_id"
	ContextKeyAdminRole   contextKey = "admin_role"
)

// AdminAuthConfig configures the control-plane admin auth middleware.
type AdminAuthConfig struct {
	MasterSecret string // SSO JWT signing secret (cfg.Security.MasterSecret)
	AdminToken   string // Optional system access token (BG_ADMIN_TOKEN) for API automation
	DevBypass    bool   // When true (dev only), allow unauthenticated access
}

// AdminAuthMiddleware protects control-plane management routes.
//
// A request is authenticated if ANY of:
//  1. It carries a valid bg_session JWT cookie (SSO session, used by the web dashboard), or
//  2. It carries Authorization: Bearer <token> matching AdminToken (used by CLI / automation).
//
// When DevBypass is true, authentication is skipped entirely. This must only be
// enabled in local development.
//
// Rationale (AGENTS.md §2.5 Security Is a Feature): the control plane could
// previously create/delete providers, API keys, and routing rules with no
// authentication at all. This middleware closes that hole while preserving the
// dashboard (cookie) and automation (bearer) access paths.
func AdminAuthMiddleware(cfg AdminAuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.DevBypass {
				next.ServeHTTP(w, r)
				return
			}

			// 1. System admin bearer token (constant-time compared).
			if cfg.AdminToken != "" {
				if tok := bearerToken(r); tok != "" &&
					subtle.ConstantTimeCompare([]byte(tok), []byte(cfg.AdminToken)) == 1 {
					next.ServeHTTP(w, r.WithContext(WithAdminContext(r.Context(), "admin-token", "admin")))
					return
				}
			}

			// 2. SSO session cookie (web dashboard).
			if cookie, err := r.Cookie("bg_session"); err == nil && cookie.Value != "" {
				if claims, err := sso.ValidateJWT(cookie.Value, cfg.MasterSecret); err == nil {
					role := claims.Role
					if role == "" {
						role = "user"
					}
					next.ServeHTTP(w, r.WithContext(WithAdminContext(r.Context(), claims.Sub, role)))
					return
				}
			}

			normalize.WriteError(w, r, http.StatusUnauthorized, "auth_error",
				"authentication required: provide a valid bg_session cookie or Authorization: Bearer <BG_ADMIN_TOKEN>",
				"unauthorized")
		})
	}
}

// WithAdminContext injects the authenticated admin identity into the request context.
func WithAdminContext(ctx context.Context, userID, role string) context.Context {
	ctx = context.WithValue(ctx, ContextKeyAdminUserID, userID)
	return context.WithValue(ctx, ContextKeyAdminRole, role)
}

// AdminUserIDFromContext returns the authenticated admin user ID, or "" if unauthenticated.
func AdminUserIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ContextKeyAdminUserID).(string); ok {
		return v
	}
	return ""
}

// AdminRoleFromContext returns the authenticated admin role, or "" if unauthenticated.
func AdminRoleFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ContextKeyAdminRole).(string); ok {
		return v
	}
	return ""
}

// RequireAdminMutation enforces role-based access on the control plane:
// authenticated users with the "viewer" role may read (GET/HEAD/OPTIONS),
// while mutating operations (POST/PUT/PATCH/DELETE) require the "admin" role.
// This runs after AdminAuthMiddleware so the role is always populated.
func RequireAdminMutation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if AdminRoleFromContext(r.Context()) != "admin" {
			normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
				"admin role required for this operation", "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// bearerToken extracts a trimmed Bearer token from the Authorization header.
func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	const prefix = "Bearer "
	if len(h) > len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
		return strings.TrimSpace(h[len(prefix):])
	}
	return ""
}
