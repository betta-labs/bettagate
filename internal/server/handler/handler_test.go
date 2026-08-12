package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
)

func TestAPIKeyHandlerRequestValidation(t *testing.T) {
	h := NewAPIKeyHandler(nil)

	req := httptest.NewRequest("POST", "/api/v1/api-keys", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 Bad Request for empty body, got %d", res.StatusCode)
	}
}

func TestProviderHandlerRequestValidation(t *testing.T) {
	h := NewProviderHandler(nil)

	req := httptest.NewRequest("POST", "/api/v1/providers", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 Bad Request for empty body, got %d", res.StatusCode)
	}
}

func TestRoutingHandlerRequestValidation(t *testing.T) {
	h := NewRoutingHandler(nil, nil)

	req := httptest.NewRequest("POST", "/api/v1/routing/rules", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 Bad Request for empty body, got %d", res.StatusCode)
	}
}

func TestOrganizationHandlerRequestValidation(t *testing.T) {
	h := NewOrganizationHandler(nil)

	req := httptest.NewRequest("POST", "/api/v1/organizations", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.Create(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 for empty body, got %d", res.StatusCode)
	}
}

func TestApplicationHandlerRequestValidation(t *testing.T) {
	h := NewApplicationHandler(nil)

	req := httptest.NewRequest("POST", "/api/v1/applications", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.Create(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 for empty body, got %d", res.StatusCode)
	}
}

func TestProviderCreate_OrgAccessDenied(t *testing.T) {
	h := NewProviderHandler(nil)

	body := `{"organization_id":"org-a","name":"p","type":"openai","base_url":"https://api.openai.com","api_key":"sk-test"}`
	req := httptest.NewRequest("POST", "/api/v1/providers", bytes.NewReader([]byte(body)))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without admin context, got %d", res.StatusCode)
	}

	// Member of org-b attempting to create in org-a is denied.
	req2 := httptest.NewRequest("POST", "/api/v1/providers", bytes.NewReader([]byte(body)))
	ctx := gwMiddleware.WithAdminOrgAccess(context.Background(), []string{"org-b"}, false)
	rec2 := httptest.NewRecorder()
	h.Create(rec2, req2.WithContext(ctx))
	if res := rec2.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 for non-member org, got %d", res.StatusCode)
	}
}

func TestAPIKeyCreate_OrgAccessDenied(t *testing.T) {
	h := NewAPIKeyHandler(nil)

	body := `{"organization_id":"org-a","name":"key-1"}`
	req := httptest.NewRequest("POST", "/api/v1/api-keys", bytes.NewReader([]byte(body)))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without admin context, got %d", res.StatusCode)
	}
}
