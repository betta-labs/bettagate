package handler

import (
	"encoding/json"
	"net/http"
	"time"

	domainWebhook "github.com/betta-labs/bettagate/internal/domain/webhook"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/betta-labs/bettagate/internal/webhook"
	"github.com/go-chi/chi/v5"
)

type WebhookHandler struct {
	repo       *postgres.WebhookRepository
	dispatcher webhook.Dispatcher
}

func NewWebhookHandler(repo *postgres.WebhookRepository, dispatcher webhook.Dispatcher) *WebhookHandler {
	return &WebhookHandler{repo: repo, dispatcher: dispatcher}
}

func (h *WebhookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var ep domainWebhook.WebhookEndpoint
	if err := json.NewDecoder(r.Body).Decode(&ep); err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid json body", "invalid_json")
		return
	}

	if ep.Name == "" || ep.URL == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "name and url are required", "missing_fields")
		return
	}
	orgID, ok := resolveWritableOrg(w, r, ep.OrganizationID)
	if !ok {
		return
	}
	ep.OrganizationID = orgID

	if len(ep.Events) == 0 {
		ep.Events = []string{"*"}
	}
	ep.Status = "active"

	if h.repo != nil {
		if err := h.repo.Create(r.Context(), &ep); err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "db_insert_failed")
			return
		}
	} else {
		ep.ID = "mem-" + ep.Name
	}

	if h.dispatcher != nil {
		h.dispatcher.RegisterEndpoint(&ep)
	}

	normalize.WriteJSON(w, http.StatusCreated, ep)
}

func (h *WebhookHandler) List(w http.ResponseWriter, r *http.Request) {
	var endpoints []*domainWebhook.WebhookEndpoint
	var err error
	if h.repo != nil {
		endpoints, err = h.repo.ListAll(r.Context())
		if err != nil {
			normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "db_query_failed")
			return
		}
	}
	if endpoints == nil {
		endpoints = []*domainWebhook.WebhookEndpoint{}
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": endpoints})
}

func (h *WebhookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "missing endpoint id", "missing_id")
		return
	}
	if _, ok := resolveWritableOrg(w, r, ""); !ok {
		return
	}

	if h.repo != nil {
		_ = h.repo.Delete(r.Context(), id)
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted"})
}

func (h *WebhookHandler) Test(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL    string `json:"url"`
		Secret string `json:"secret"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	if req.URL == "" {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "url is required", "missing_url")
		return
	}

	testEndpoint := &domainWebhook.WebhookEndpoint{
		ID:     "test-ep",
		Name:   "Test Endpoint",
		URL:    req.URL,
		Secret: req.Secret,
		Events: []string{"*"},
		Status: "active",
	}

	if h.dispatcher != nil {
		h.dispatcher.RegisterEndpoint(testEndpoint)
		h.dispatcher.Dispatch(&domainWebhook.WebhookEvent{
			EventID:   "evt-test-12345",
			EventType: "circuit_breaker.tripped",
			Timestamp: time.Now().UTC(),
			Data: map[string]any{
				"message":     "Test Webhook Event from BettaGate Control Plane",
				"provider_id": "test-provider",
			},
		})
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "test_event_dispatched", "url": req.URL})
}
