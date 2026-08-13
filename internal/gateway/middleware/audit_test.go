package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditMiddleware_RecordsSuccessfulMutation(t *testing.T) {
	var got *AuditEvent
	recorder := func(_ context.Context, evt *AuditEvent) { got = evt }

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := AuditMiddleware(recorder)(next)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/providers/prov-1", nil)
	ctx := WithAdminContext(req.Context(), "user-1", "admin")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req.WithContext(ctx))

	if got == nil {
		t.Fatal("expected audit event for successful mutation")
	}
	if got.Action != "delete" || got.ResourceType != "provider" || got.ResourceID != "prov-1" {
		t.Errorf("unexpected event: %+v", got)
	}
	if got.ActorUserID != "user-1" || got.ActorRole != "admin" {
		t.Errorf("actor not captured: %+v", got)
	}
}

func TestAuditMiddleware_SkipsReadsAndFailures(t *testing.T) {
	count := 0
	recorder := func(_ context.Context, _ *AuditEvent) { count++ }

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	fail := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadRequest) })
	handler := AuditMiddleware(recorder)(ok)
	failHandler := AuditMiddleware(recorder)(fail)

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil))
	failHandler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/providers", nil))

	if count != 0 {
		t.Errorf("expected no audit events for GET and failed POST, got %d", count)
	}
}

func TestResourceForPath(t *testing.T) {
	cases := []struct {
		path, typ, id string
	}{
		{"/api/v1/providers", "provider", ""},
		{"/api/v1/providers/abc", "provider", "abc"},
		{"/api/v1/api-keys", "api_key", ""},
		{"/api/v1/routing/rules/rule-1", "routing_rule", "rule-1"},
		{"/api/v1/organizations/org-a/members/user-1", "organization", "org-a"},
		{"/api/v1/budgets", "budget", ""},
	}
	for _, c := range cases {
		typ, id := resourceForPath(c.path)
		if typ != c.typ || id != c.id {
			t.Errorf("resourceForPath(%q) = (%q, %q), want (%q, %q)", c.path, typ, id, c.typ, c.id)
		}
	}
}
