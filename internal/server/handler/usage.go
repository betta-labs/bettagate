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
	limitStr := r.URL.Query().Get("limit")
	limit := 50
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			limit = parsed
		}
	}

	events, err := h.repo.ListEvents(r.Context(), limit)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "query_failed")
		return
	}

	if events == nil {
		events = []*domainUsage.UsageEvent{}
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": events})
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
