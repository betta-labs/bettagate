package handler

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	domainAudit "github.com/betta-labs/bettagate/internal/domain/audit"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
)

type AuditHandler struct {
	repo    *postgres.AdminEventRepository
	reqRepo *postgres.RequestAuditRepository
}

func NewAuditHandler(repo *postgres.AdminEventRepository, reqRepo *postgres.RequestAuditRepository) *AuditHandler {
	return &AuditHandler{repo: repo, reqRepo: reqRepo}
}

// List returns the admin audit trail. Only platform admins may read it.
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, all := gwMiddleware.AdminOrgAccess(r.Context()); !all {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"platform admin role required to view audit events", "forbidden")
		return
	}
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainAudit.AdminEvent{}})
		return
	}

	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			limit = parsed
		}
	}
	events, err := h.repo.List(r.Context(), limit)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if events == nil {
		events = []*domainAudit.AdminEvent{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": events})
}

// ListRequests returns opt-in request/response text payload audit logs.
func (h *AuditHandler) ListRequests(w http.ResponseWriter, r *http.Request) {
	if h.reqRepo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainAudit.RequestAuditLog{}})
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	limit := 50
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Search single request_id if provided
	if reqID := r.URL.Query().Get("request_id"); reqID != "" {
		item, err := h.reqRepo.GetByRequestID(r.Context(), reqID)
		if err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
			return
		}
		if item == nil {
			normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainAudit.RequestAuditLog{}})
			return
		}
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainAudit.RequestAuditLog{item}})
		return
	}

	logs, err := h.reqRepo.ListByOrg(r.Context(), orgID, limit, offset)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if logs == nil {
		logs = []*domainAudit.RequestAuditLog{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": logs})
}

// Export streams the admin audit trail as CSV (platform admins only).
func (h *AuditHandler) Export(w http.ResponseWriter, r *http.Request) {
	if _, all := gwMiddleware.AdminOrgAccess(r.Context()); !all {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"platform admin role required to export audit events", "forbidden")
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="bettagate-audit.csv"`)
	writer := csv.NewWriter(w)
	defer writer.Flush()

	_ = writer.Write([]string{"created_at", "actor_user_id", "actor_role", "action", "resource_type", "resource_id", "detail"})
	if h.repo == nil {
		return
	}
	limit := 1000
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 5000 {
			limit = parsed
		}
	}
	events, err := h.repo.List(r.Context(), limit)
	if err != nil {
		return
	}
	for _, evt := range events {
		detail := ""
		if len(evt.Detail) > 0 {
			if b, err := json.Marshal(evt.Detail); err == nil {
				detail = string(b)
			}
		}
		_ = writer.Write([]string{
			evt.CreatedAt.UTC().Format(time.RFC3339),
			evt.ActorUserID, evt.ActorRole, evt.Action, evt.ResourceType, evt.ResourceID, detail,
		})
	}
}
