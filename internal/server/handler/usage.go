package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
)

type UsageHandler struct {
	repo *postgres.UsageRepository
}

func NewUsageHandler(repo *postgres.UsageRepository) *UsageHandler {
	return &UsageHandler{repo: repo}
}

func (h *UsageHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" {
		orgID = "*"
	}

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	now := time.Now()
	from := now.AddDate(0, 0, -30) // default last 30 days
	to := now

	if fromStr != "" {
		if parsed, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = parsed
		}
	}
	if toStr != "" {
		if parsed, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = parsed
		}
	}

	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, &domainUsage.UsageSummary{
			OrgID:       orgID,
			PeriodStart: from,
			PeriodEnd:   to,
		})
		return
	}

	summary, err := h.repo.GetSummary(r.Context(), orgID, from, to)
	if err != nil {
		// Fallback empty summary
		summary = &domainUsage.UsageSummary{
			OrgID:       orgID,
			PeriodStart: from,
			PeriodEnd:   to,
		}
	}

	normalize.WriteJSON(w, http.StatusOK, summary)
}

func (h *UsageHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainUsage.UsageEvent{}})
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	if orgID != "" && orgID != "*" && !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 50
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			limit = parsed
		}
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	events, err := h.repo.ListEvents(r.Context(), orgID, from, to, limit)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	if events == nil {
		events = []*domainUsage.UsageEvent{}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": events})
}

func (h *UsageHandler) ExportEventsCSV(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		http.Error(w, "usage repository unavailable", http.StatusServiceUnavailable)
		return
	}

	orgID := r.URL.Query().Get("organization_id")
	if orgID != "" && orgID != "*" && !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	events, err := h.repo.ListEvents(r.Context(), orgID, from, to, 10000)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="usage-events.csv"`)
	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{"request_id", "created_at", "status", "model", "provider", "input_tokens", "output_tokens", "total_tokens", "cost_usd", "latency_ms", "cache_hit"})
	for _, e := range events {
		model := ""
		if e.ModelID != nil {
			model = *e.ModelID
		}
		provider := ""
		if e.ProviderID != nil {
			provider = *e.ProviderID
		}
		cost := 0.0
		if e.EstimatedCost != nil {
			cost = *e.EstimatedCost
		}
		latency := int64(0)
		if e.LatencyMs != nil {
			latency = *e.LatencyMs
		}

		_ = cw.Write([]string{
			e.RequestID,
			e.CreatedAt.Format(time.RFC3339),
			e.Status,
			model,
			provider,
			strconv.Itoa(e.InputTokens),
			strconv.Itoa(e.OutputTokens),
			strconv.Itoa(e.TotalTokens),
			fmt.Sprintf("%.6f", cost),
			strconv.FormatInt(latency, 10),
			strconv.FormatBool(e.CacheHit),
		})
	}
}

func (h *UsageHandler) GetAppBreakdown(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainUsage.UsageSummary{}})
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	rows, err := h.repo.GetAppBreakdown(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if rows == nil {
		rows = []*domainUsage.UsageSummary{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// ExportAppsCSV streams the per-application usage rollup as CSV for finance /
// owners who need reports rather than the console UI.
func (h *UsageHandler) ExportAppsCSV(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		http.Error(w, "usage repository unavailable", http.StatusServiceUnavailable)
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	rows, err := h.repo.GetAppBreakdown(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="usage-apps.csv"`)
	cw := csv.NewWriter(w)
	defer cw.Flush()
	_ = cw.Write([]string{"application", "requests", "prompt_tokens", "completion_tokens", "total_tokens", "cost_usd"})
	for _, s := range rows {
		_ = cw.Write([]string{
			s.AppName,
			strconv.FormatInt(s.TotalRequests, 10),
			strconv.FormatInt(s.TotalPromptTokens, 10),
			strconv.FormatInt(s.TotalCompletionTokens, 10),
			strconv.FormatInt(s.TotalTokens, 10),
			fmt.Sprintf("%.4f", s.TotalCost),
		})
	}
}

func (h *UsageHandler) GetTimeseries(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID != "" && orgID != "*" && !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainUsage.TimeseriesPoint{}})
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	points, err := h.repo.GetTimeseries(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if points == nil {
		points = []*domainUsage.TimeseriesPoint{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": points})
}

func (h *UsageHandler) GetProjectBreakdown(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainUsage.UsageSummary{}})
		return
	}
	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	rows, err := h.repo.GetProjectBreakdown(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if rows == nil {
		rows = []*domainUsage.UsageSummary{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// ExportProjectBreakdown streams a CSV for department / project chargeback reconciliation.
func (h *UsageHandler) ExportProjectBreakdown(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		w.WriteHeader(http.StatusOK)
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	rows, err := h.repo.GetProjectBreakdown(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="chargeback-projects.csv"`)
	cw := csv.NewWriter(w)
	defer cw.Flush()
	_ = cw.Write([]string{"project", "requests", "prompt_tokens", "completion_tokens", "total_tokens", "cost_usd"})
	for _, s := range rows {
		_ = cw.Write([]string{
			s.ProjectName,
			strconv.FormatInt(s.TotalRequests, 10),
			strconv.FormatInt(s.TotalPromptTokens, 10),
			strconv.FormatInt(s.TotalCompletionTokens, 10),
			strconv.FormatInt(s.TotalTokens, 10),
			fmt.Sprintf("%.4f", s.TotalCost),
		})
	}
}

// GetUserBreakdown returns aggregated usage per employee / user.
func (h *UsageHandler) GetUserBreakdown(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": []*domainUsage.UserUsageSummary{}})
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	rows, err := h.repo.GetUserBreakdown(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	if rows == nil {
		rows = []*domainUsage.UserUsageSummary{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// ExportUserBreakdown streams a CSV for employee-level token usage.
func (h *UsageHandler) ExportUserBreakdown(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		w.WriteHeader(http.StatusOK)
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	rows, err := h.repo.GetUserBreakdown(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="usage-users.csv"`)
	cw := csv.NewWriter(w)
	defer cw.Flush()
	_ = cw.Write([]string{"user_id", "email", "requests", "prompt_tokens", "completion_tokens", "total_tokens", "cost_usd"})
	for _, s := range rows {
		_ = cw.Write([]string{
			s.UserID,
			s.UserEmail,
			strconv.FormatInt(s.TotalRequests, 10),
			strconv.FormatInt(s.TotalPromptTokens, 10),
			strconv.FormatInt(s.TotalCompletionTokens, 10),
			strconv.FormatInt(s.TotalTokens, 10),
			fmt.Sprintf("%.4f", s.TotalCost),
		})
	}
}

// GetInterceptionSummary returns counts of blocked requests categorized by reason.
func (h *UsageHandler) GetInterceptionSummary(w http.ResponseWriter, r *http.Request) {
	orgID := r.URL.Query().Get("organization_id")
	if orgID == "" || orgID == "*" {
		orgID = defaultOrgID
	}
	if !gwMiddleware.OrgAllowed(r.Context(), orgID) {
		normalize.WriteError(w, r, http.StatusForbidden, "auth_error",
			"you do not have access to this organization", "forbidden")
		return
	}
	if h.repo == nil {
		normalize.WriteJSON(w, http.StatusOK, &domainUsage.InterceptionSummary{})
		return
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now
	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			to = parsed
		}
	}

	summary, err := h.repo.GetInterceptionSummary(r.Context(), orgID, from, to)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}
	normalize.WriteJSON(w, http.StatusOK, summary)
}
