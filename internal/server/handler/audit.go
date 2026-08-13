package handler

import (
	"net/http"
	"strconv"

	domainAudit "github.com/betta-labs/bettagate/internal/domain/audit"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
)

type AuditHandler struct {
	repo *postgres.AdminEventRepository
}

func NewAuditHandler(repo *postgres.AdminEventRepository) *AuditHandler {
	return &AuditHandler{repo: repo}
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
