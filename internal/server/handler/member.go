package handler

import (
	"context"
	"encoding/json"
	"net/http"

	domainUser "github.com/betta-labs/bettagate/internal/domain/user"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

// OrgAdminCheck reports whether a user holds the org-scoped admin role.
type OrgAdminCheck func(ctx context.Context, userID, orgID string) (bool, error)

type MemberHandler struct {
	userRepo   *postgres.UserRepository
	isOrgAdmin OrgAdminCheck
}

func NewMemberHandler(userRepo *postgres.UserRepository, isOrgAdmin OrgAdminCheck) *MemberHandler {
	return &MemberHandler{userRepo: userRepo, isOrgAdmin: isOrgAdmin}
}

// canManage authorizes member management: platform admins (global role admin /
// system token) and org-scoped admins may manage members; plain members may not.
func (h *MemberHandler) canManage(w http.ResponseWriter, r *http.Request, orgID string) bool {
	_, all := gwMiddleware.AdminOrgAccess(r.Context())
	if all {
		return true
	}
	if h.isOrgAdmin != nil {
		userID := gwMiddleware.AdminUserIDFromContext(r.Context())
		if userID != "" {
			if ok, err := h.isOrgAdmin(r.Context(), userID, orgID); err == nil && ok {
				return true
			}
		}
	}
	normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
		"org admin role required to manage members", "forbidden")
	return false
}

func (h *MemberHandler) List(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")
	if orgID == "" {
		orgID = r.URL.Query().Get("organization_id")
	}
	if orgID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "organization id is required", "missing_id")
		return
	}
	if !h.canManage(w, r, orgID) {
		return
	}
	if h.userRepo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []any{}})
		return
	}

	members, err := h.userRepo.ListOrgMembers(r.Context(), orgID)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if members == nil {
		members = []*domainUser.OrgMember{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": members})
}

type addMemberRequest struct {
	Email string `json:"email"`
	Role  string `json:"role,omitempty"`
}

func (h *MemberHandler) Add(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")
	if orgID == "" {
		orgID = r.URL.Query().Get("organization_id")
	}
	if orgID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "organization id is required", "missing_id")
		return
	}
	var req addMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if req.Email == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "email is required", "missing_parameters")
		return
	}
	if !h.canManage(w, r, orgID) {
		return
	}
	if h.userRepo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "user repository unavailable", "unavailable")
		return
	}

	user, err := h.userRepo.GetByEmail(r.Context(), req.Email)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if user == nil {
		normalize.WriteError(w, r, http.StatusNotFound, "invalid_request_error", "user not found by email", "user_not_found")
		return
	}
	if err := h.userRepo.AddOrgMembership(r.Context(), user.ID, orgID, req.Role); err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "add_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusCreated, map[string]any{
		"user_id": user.ID, "email": user.Email, "organization_id": orgID, "role": req.Role,
	})
}

type updateMemberRoleRequest struct {
	Role string `json:"role"`
}

func (h *MemberHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")
	userID := chi.URLParam(r, "userID")
	if orgID == "" {
		orgID = r.URL.Query().Get("organization_id")
	}
	if userID == "" {
		userID = r.URL.Query().Get("user_id")
	}
	if orgID == "" || userID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "organization id and user id are required", "missing_parameters")
		return
	}
	var req updateMemberRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid JSON body", "invalid_json")
		return
	}
	if !h.canManage(w, r, orgID) {
		return
	}
	if h.userRepo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "user repository unavailable", "unavailable")
		return
	}
	if err := h.userRepo.UpdateOrgMembershipRole(r.Context(), userID, orgID, req.Role); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "update_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"user_id": userID, "organization_id": orgID, "role": req.Role,
	})
}

func (h *MemberHandler) Remove(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")
	userID := chi.URLParam(r, "userID")
	if orgID == "" {
		orgID = r.URL.Query().Get("organization_id")
	}
	if userID == "" {
		userID = r.URL.Query().Get("user_id")
	}
	if orgID == "" || userID == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "organization id and user id are required", "missing_parameters")
		return
	}
	if !h.canManage(w, r, orgID) {
		return
	}
	if h.userRepo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "user repository unavailable", "unavailable")
		return
	}
	if err := h.userRepo.RemoveOrgMembership(r.Context(), userID, orgID); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", err.Error(), "remove_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "removed", "user_id": userID, "organization_id": orgID})
}
