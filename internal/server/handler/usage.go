package handler

import (
	"net/http"
	"strconv"
	"time"

	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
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
