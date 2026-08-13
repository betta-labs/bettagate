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

func TestMemberList_RequiresAuthorization(t *testing.T) {
	h := NewMemberHandler(nil, nil)
	req := httptest.NewRequest("GET", "/api/v1/organizations/org-a/members?organization_id=org-a", nil)
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without admin context, got %d", res.StatusCode)
	}
}

func TestMemberList_PlainMemberDenied(t *testing.T) {
	h := NewMemberHandler(nil, func(_ context.Context, _, _ string) (bool, error) { return false, nil })
	req := httptest.NewRequest("GET", "/api/v1/organizations/org-a/members?organization_id=org-a", nil)
	ctx := gwMiddleware.WithAdminOrgAccess(context.Background(), []string{"org-a"}, false)
	ctx = gwMiddleware.WithAdminContext(ctx, "member-1", "user")
	rec := httptest.NewRecorder()
	h.List(rec, req.WithContext(ctx))
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 for plain member, got %d", res.StatusCode)
	}
}

func TestMemberList_OrgAdminAndPlatformAdminAllowed(t *testing.T) {
	// Org-scoped admin passes the isOrgAdmin check.
	h := NewMemberHandler(nil, func(_ context.Context, _, _ string) (bool, error) { return true, nil })
	req := httptest.NewRequest("GET", "/api/v1/organizations/org-a/members?organization_id=org-a", nil)
	ctx := gwMiddleware.WithAdminOrgAccess(context.Background(), []string{"org-a"}, false)
	ctx = gwMiddleware.WithAdminContext(ctx, "org-admin", "user")
	rec := httptest.NewRecorder()
	h.List(rec, req.WithContext(ctx))
	if res := rec.Result(); res.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for org admin, got %d", res.StatusCode)
	}

	// Platform admin bypasses org checks entirely.
	h2 := NewMemberHandler(nil, nil)
	req2 := httptest.NewRequest("GET", "/api/v1/organizations/org-a/members?organization_id=org-a", nil)
	ctx2 := gwMiddleware.WithAdminOrgAccess(context.Background(), nil, true)
	rec2 := httptest.NewRecorder()
	h2.List(rec2, req2.WithContext(ctx2))
	if res := rec2.Result(); res.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for platform admin, got %d", res.StatusCode)
	}
}

func TestMemberAdd_Validation(t *testing.T) {
	h := NewMemberHandler(nil, nil)

	// Empty body -> 400 before authorization.
	req := httptest.NewRequest("POST", "/api/v1/organizations/org-a/members?organization_id=org-a", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.Add(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for missing email, got %d", res.StatusCode)
	}

	// Valid body without authorization -> 403.
	req2 := httptest.NewRequest("POST", "/api/v1/organizations/org-a/members?organization_id=org-a", bytes.NewReader([]byte(`{"email":"dev@bettagate.io"}`)))
	rec2 := httptest.NewRecorder()
	h.Add(rec2, req2)
	if res := rec2.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without admin context, got %d", res.StatusCode)
	}
}

func TestAuditList_RequiresPlatformAdmin(t *testing.T) {
	h := NewAuditHandler(nil)

	// No admin context -> 403.
	req := httptest.NewRequest("GET", "/api/v1/audit/events", nil)
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without platform admin, got %d", res.StatusCode)
	}

	// Platform admin + nil repo -> 200 empty.
	req2 := httptest.NewRequest("GET", "/api/v1/audit/events", nil)
	ctx := gwMiddleware.WithAdminOrgAccess(context.Background(), nil, true)
	rec2 := httptest.NewRecorder()
	h.List(rec2, req2.WithContext(ctx))
	if res := rec2.Result(); res.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for platform admin, got %d", res.StatusCode)
	}
}

func TestPromptHandlerValidation(t *testing.T) {
	h := NewPromptHandler(nil)

	// Empty body -> 400 before auth.
	req := httptest.NewRequest("POST", "/api/v1/prompts", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for missing name/template, got %d", res.StatusCode)
	}

	// Valid body without admin context -> 403.
	req2 := httptest.NewRequest("POST", "/api/v1/prompts", bytes.NewReader([]byte(`{"name":"support","template":"Hi {{user}}"}`)))
	rec2 := httptest.NewRecorder()
	h.Create(rec2, req2)
	if res := rec2.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without admin context, got %d", res.StatusCode)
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

	// A plain member (role=member) of org-a cannot create providers.
	req3 := httptest.NewRequest("POST", "/api/v1/providers", bytes.NewReader([]byte(body)))
	ctx3 := gwMiddleware.WithAdminOrgAccess(context.Background(), []string{"org-a"}, false)
	ctx3 = gwMiddleware.WithAdminOrgRoles(ctx3, map[string]string{"org-a": "member"})
	rec3 := httptest.NewRecorder()
	h.Create(rec3, req3.WithContext(ctx3))
	if res := rec3.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 for plain member, got %d", res.StatusCode)
	}

	// Org admin of org-a passes the write check (nil repo -> 503, not panic).
	req4 := httptest.NewRequest("POST", "/api/v1/providers", bytes.NewReader([]byte(body)))
	ctx4 := gwMiddleware.WithAdminOrgAccess(context.Background(), []string{"org-a"}, false)
	ctx4 = gwMiddleware.WithAdminOrgRoles(ctx4, map[string]string{"org-a": "admin"})
	rec4 := httptest.NewRecorder()
	h.Create(rec4, req4.WithContext(ctx4))
	if res := rec4.Result(); res.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("expected 503 with nil repo for org admin, got %d", res.StatusCode)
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
