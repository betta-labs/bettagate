package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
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

type auditResponseItem struct {
	*domainAudit.RequestAuditLog
	CURLCommand    string `json:"curl_command"`
	DiagnosticHint string `json:"diagnostic_hint"`
}

func enrichAuditLog(item *domainAudit.RequestAuditLog) auditResponseItem {
	model := item.Model
	if model == "" {
		model = "gpt-4o"
	}
	prompt := item.AnonymizedPrompt
	if prompt == "" {
		prompt = "Hello from BettaGate"
	}

	curlCmd := fmt.Sprintf(`curl -X POST "http://localhost:8080/v1/chat/completions" \
  -H "Authorization: Bearer <YOUR_API_KEY>" \
  -H "Content-Type: application/json" \
  -d '{"model": %q, "messages": [{"role": "user", "content": %q}]}'`, model, prompt)

	hint := "Request processed successfully."
	switch item.StatusCode {
	case 400:
		hint = "Invalid Request: Check request parameters or prompt injection guardrail block."
	case 401:
		hint = "Authentication Failed: Verify BettaGate API key prefix (sk-betta-live-...) and hash."
	case 403:
		hint = "Budget / Quota Exhausted or Organization write permission denied."
	case 429:
		hint = "Rate Limited: RPM/TPM limit exceeded or upstream 429 backoff triggered."
	case 500, 502, 503, 504:
		hint = "Upstream Provider Failure: All failover target targets failed or circuit breaker tripped."
	}

	return auditResponseItem{
		RequestAuditLog: item,
		CURLCommand:     curlCmd,
		DiagnosticHint:  hint,
	}
}

// List returns administrative audit events (platform admins only).
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, all := gwMiddleware.AdminOrgAccess(r.Context()); !all {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"platform admin role required to access admin audit events", "forbidden")
		return
	}

	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*postgres.AdminEventRepository{}})
		return
	}

	limit := 100
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}

	events, err := h.repo.List(r.Context(), limit)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": events})
}

// ListRequests returns content-level request payload audit logs.
func (h *AuditHandler) ListRequests(w http.ResponseWriter, r *http.Request) {
	if h.reqRepo == nil {
		normalize.WriteError(w, r, http.StatusServiceUnavailable, "server_error", "request audit repository unavailable", "unavailable")
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" {
		orgID = defaultOrgID
	}
	orgID, ok := resolveAllowedOrg(w, r, orgID)
	if !ok {
		return
	}

	limit := 50
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 200 {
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
			normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []auditResponseItem{}})
			return
		}
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []auditResponseItem{enrichAuditLog(item)}})
		return
	}

	logs, err := h.reqRepo.ListByOrg(r.Context(), orgID, limit, offset)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	enriched := make([]auditResponseItem, len(logs))
	for i, l := range logs {
		enriched[i] = enrichAuditLog(l)
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": enriched})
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

	actorID := gwMiddleware.AdminUserIDFromContext(r.Context())
	actorRole := gwMiddleware.AdminRoleFromContext(r.Context())
	if actorID == "" {
		actorID = "system"
	}
	if actorRole == "" {
		actorRole = "admin"
	}

	limit := 1000
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 5000 {
			limit = parsed
		}
	}

	// Record audit of the auditor (traceability of export actions)
	_ = h.repo.Insert(r.Context(), &domainAudit.AdminEvent{
		ActorUserID:  actorID,
		ActorRole:    actorRole,
		Action:       "audit.export",
		ResourceType: "admin_events",
		ResourceID:   "export-csv",
		Detail: map[string]any{
			"format": "csv",
			"limit":  limit,
			"ip":     r.RemoteAddr,
		},
		CreatedAt: time.Now(),
	})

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
