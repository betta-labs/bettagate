package handler

import (
	"encoding/json"
	"net/http"

	domainGuard "github.com/betta-labs/bettagate/internal/domain/guardrail"
	"github.com/betta-labs/bettagate/internal/gateway/guardrail"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type GuardrailHandler struct {
	repo   *postgres.GuardrailRepository
	engine guardrail.Engine
}

func NewGuardrailHandler(repo *postgres.GuardrailRepository, engine guardrail.Engine) *GuardrailHandler {
	return &GuardrailHandler{repo: repo, engine: engine}
}

func (h *GuardrailHandler) Create(w http.ResponseWriter, r *http.Request) {
	var rule domainGuard.GuardrailRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid json body", "invalid_json")
		return
	}

	if rule.Name == "" || len(rule.Patterns) == 0 {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name and patterns are required", "missing_fields")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, rule.OrganizationID)
	if !ok {
		return
	}
	rule.OrganizationID = orgID

	if rule.Action == "" {
		rule.Action = domainGuard.ActionBlock
	}
	if rule.Category == "" {
		rule.Category = domainGuard.CategoryPromptInjection
	}
	rule.Status = "active"

	if h.repo != nil {
		if err := h.repo.Create(r.Context(), &rule); err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "db_insert_failed")
			return
		}
	} else {
		rule.ID = "mem-" + rule.Name
	}

	if h.engine != nil {
		h.engine.AddRule(&rule)
	}

	normalize.WriteJSON(w, http.StatusCreated, rule)
}

func (h *GuardrailHandler) List(w http.ResponseWriter, r *http.Request) {
	var rules []*domainGuard.GuardrailRule
	var err error
	if h.repo != nil {
		rules, err = h.repo.ListAll(r.Context())
		if err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "db_query_failed")
			return
		}
	}
	if rules == nil {
		rules = []*domainGuard.GuardrailRule{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": rules})
}

func (h *GuardrailHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "missing rule id", "missing_id")
		return
	}
	if _, ok := resolveWritableOrg(w, r, ""); !ok {
		return
	}

	if h.repo != nil {
		_ = h.repo.Delete(r.Context(), id)
	}
	if h.engine != nil {
		h.engine.RemoveRule(id)
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted"})
}
