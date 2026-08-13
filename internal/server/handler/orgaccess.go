package handler

import (
	"net/http"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

const defaultOrgID = "00000000-0000-0000-0000-000000000001"

// resolveAllowedOrg resolves the effective organization (defaulting to the
// default org for v0.1 single-org deployments) and verifies the authenticated
// admin may operate on it. On denial it writes a 403 and returns ok=false.
func resolveAllowedOrg(w http.ResponseWriter, r *http.Request, orgID string) (string, bool) {
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return "", false
	}
	return orgID, true
}

// resolveWritableOrg is resolveAllowedOrg plus the org-scoped write check:
// only platform admins and org admins may mutate org-scoped resources.
func resolveWritableOrg(w http.ResponseWriter, r *http.Request, orgID string) (string, bool) {
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) || !gwMiddleware.OrgCanWrite(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"org admin role required for this operation", "forbidden")
		return "", false
	}
	return orgID, true
}

// adminOrgScope returns the caller's accessible organizations. When all is
// true the caller is a platform admin / system token and sees everything.
func adminOrgScope(r *http.Request) (orgs []string, all bool) {
	return gwMiddleware.AdminOrgAccess(r.Context())
}
