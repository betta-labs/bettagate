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
	ContextKeyAdminUserID   contextKey = "admin_user_id"
	ContextKeyAdminRole     contextKey = "admin_role"
	ContextKeyAdminOrgs     contextKey = "admin_orgs"
	ContextKeyAdminOrgRoles contextKey = "admin_org_roles"
	ContextKeyAdminAllOrgs  contextKey = "admin_all_orgs"
)

// OrgMembership is a user's membership in an organization with its org-scoped
// role ("member" or "admin"). Role "admin" grants write access to that org's
// providers/keys/routing/guardrails; "member" is read-only at org scope.
type OrgMembership struct {
	OrgID string
	Role  string
}

// OrgMembershipLookup returns the organizations a user belongs to with their
// org-scoped roles. Used to scope control-plane access for non-platform-admin
// SSO users.
type OrgMembershipLookup func(ctx context.Context, userID string) ([]OrgMembership, error)

// AdminAuthConfig configures the control-plane admin auth middleware.
type AdminAuthConfig struct {
	MasterSecret string // SSO JWT signing secret (cfg.Security.MasterSecret)
	AdminToken   string // Optional system access token (BG_ADMIN_TOKEN) for API automation
	DevBypass    bool   // When true (dev only), allow unauthenticated access
	OrgLookup    OrgMembershipLookup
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
				ctx := WithAdminContext(r.Context(), "dev-admin", "admin")
				ctx = WithAdminOrgAccess(ctx, nil, true)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// 1. System admin bearer token (constant-time compared).
			if cfg.AdminToken != "" {
				if tok := bearerToken(r); tok != "" &&
					subtle.ConstantTimeCompare([]byte(tok), []byte(cfg.AdminToken)) == 1 {
					ctx := WithAdminContext(r.Context(), "admin-token", "admin")
					ctx = WithAdminOrgAccess(ctx, nil, true)
					next.ServeHTTP(w, r.WithContext(ctx))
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
					ctx := WithAdminContext(r.Context(), claims.Sub, role)
					if role == "admin" {
						// Platform admins operate across all organizations.
						ctx = WithAdminOrgAccess(ctx, nil, true)
					} else if cfg.OrgLookup != nil {
						memberships, lookupErr := cfg.OrgLookup(r.Context(), claims.Sub)
						if lookupErr != nil {
							normalize.WriteError(w, r, http.StatusUnauthorized, "auth_error",
								"could not resolve organization access", "org_lookup_failed")
							return
						}
						orgs := make([]string, 0, len(memberships))
						roles := make(map[string]string, len(memberships))
						for _, m := range memberships {
							orgs = append(orgs, m.OrgID)
							roles[m.OrgID] = m.Role
						}
						ctx = WithAdminOrgAccess(ctx, orgs, false)
						ctx = WithAdminOrgRoles(ctx, roles)
					} else {
						ctx = WithAdminOrgAccess(ctx, nil, false)
					}
					next.ServeHTTP(w, r.WithContext(ctx))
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
// authenticated users with the "viewer" role (or empty role) may only read
// (GET/HEAD/OPTIONS), while mutating operations (POST/PUT/PATCH/DELETE)
// require an active non-viewer role ("admin", "team_leader", "member", "user").
// Resource-level handlers further enforce org-admin or project-leader/member scope.
func RequireAdminMutation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		role := AdminRoleFromContext(r.Context())
		switch role {
		case "admin", "team_leader", "member", "user":
			next.ServeHTTP(w, r)
		default:
			normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
				"mutation not permitted for viewer or unauthenticated role", "forbidden")
		}
	})
}

// WithAdminOrgAccess stores the organizations the authenticated admin may
// operate on. allOrgs=true grants unrestricted access (platform admin / system
// token / dev bypass).
func WithAdminOrgAccess(ctx context.Context, orgs []string, allOrgs bool) context.Context {
	ctx = context.WithValue(ctx, ContextKeyAdminOrgs, orgs)
	return context.WithValue(ctx, ContextKeyAdminAllOrgs, allOrgs)
}

// WithAdminOrgRoles stores the org-scoped roles of the authenticated admin.
func WithAdminOrgRoles(ctx context.Context, roles map[string]string) context.Context {
	return context.WithValue(ctx, ContextKeyAdminOrgRoles, roles)
}

// AdminOrgAccess returns the caller's allowed organizations. The boolean is
// true when access is unrestricted (all orgs).
func AdminOrgAccess(ctx context.Context) ([]string, bool) {
	all, _ := ctx.Value(ContextKeyAdminAllOrgs).(bool)
	orgs, _ := ctx.Value(ContextKeyAdminOrgs).([]string)
	return orgs, all
}

// OrgAllowed reports whether the authenticated admin may operate on orgID.
// Requests without any admin context are denied (fail closed).
func OrgAllowed(ctx context.Context, orgID string) bool {
	if orgID == "" {
		return false
	}
	orgs, all := AdminOrgAccess(ctx)
	if all {
		return true
	}
	for _, o := range orgs {
		if o == orgID {
			return true
		}
	}
	return false
}

// AdminOrgRole returns the caller's role within orgID ("" when not a member).
func AdminOrgRole(ctx context.Context, orgID string) string {
	roles, _ := ctx.Value(ContextKeyAdminOrgRoles).(map[string]string)
	return roles[orgID]
}

// OrgCanWrite reports whether the authenticated caller may mutate org-wide
// resources in orgID: platform admins always, otherwise org-scoped "admin" or "org_admin" role.
func OrgCanWrite(ctx context.Context, orgID string) bool {
	if _, all := AdminOrgAccess(ctx); all {
		return true
	}
	role := AdminOrgRole(ctx, orgID)
	return role == "admin" || role == "org_admin"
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
