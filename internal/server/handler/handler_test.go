package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainProvider "github.com/betta-labs/bettagate/internal/domain/provider"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	gatewayProvider "github.com/betta-labs/bettagate/internal/provider"
	"github.com/go-chi/chi/v5"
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

	// Without platform admin context -> 403 Forbidden.
	req := httptest.NewRequest("POST", "/api/v1/organizations", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected status 403 without platform admin, got %d", res.StatusCode)
	}

	// With platform admin context + empty body -> 400 Bad Request.
	req2 := httptest.NewRequest("POST", "/api/v1/organizations", bytes.NewReader([]byte("{}")))
	ctx := gwMiddleware.WithAdminOrgAccess(context.Background(), nil, true)
	rec2 := httptest.NewRecorder()
	h.Create(rec2, req2.WithContext(ctx))
	if res := rec2.Result(); res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 for empty body, got %d", res.StatusCode)
	}
}

func TestSSOHandler_TokenLoginAndMockGate(t *testing.T) {
	h := NewSSOHandler(nil, "0123456789abcdef0123456789abcdef")
	h.SetAllowMock(false)
	h.SetAdminToken("bootstrap-secret-token")

	// ListProviders reports mock_enabled=false and token_login_enabled=true.
	provReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/providers", nil)
	provRec := httptest.NewRecorder()
	h.ListProviders(provRec, provReq)
	if provRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from ListProviders, got %d", provRec.Code)
	}
	var provBody map[string]any
	if err := json.NewDecoder(provRec.Body).Decode(&provBody); err != nil {
		t.Fatalf("decode providers: %v", err)
	}
	if provBody["mock_enabled"] != false || provBody["token_login_enabled"] != true {
		t.Fatalf("unexpected auth config flags: %+v", provBody)
	}

	// Mock login is forbidden when disabled.
	r := chi.NewRouter()
	r.Get("/api/v1/auth/login/{provider}", h.Login)
	r.Post("/api/v1/auth/token-login", h.TokenLogin)

	mockReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/login/mock", nil)
	mockRec := httptest.NewRecorder()
	r.ServeHTTP(mockRec, mockReq)
	if mockRec.Code != http.StatusForbidden {
		t.Errorf("expected 403 for disabled mock login, got %d", mockRec.Code)
	}

	// Wrong token returns 401.
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token-login", strings.NewReader(`{"token":"wrong"}`))
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid token, got %d", badRec.Code)
	}

	// Valid token returns 200 and sets bg_session cookie.
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token-login", strings.NewReader(`{"token":"bootstrap-secret-token"}`))
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid token login, got %d (%s)", okRec.Code, okRec.Body.String())
	}
	var hasSessionCookie bool
	for _, c := range okRec.Result().Cookies() {
		if c.Name == "bg_session" && c.Value != "" {
			hasSessionCookie = true
		}
	}
	if !hasSessionCookie {
		t.Error("expected bg_session cookie to be set after TokenLogin")
	}
}

func TestGuardrailAndModelHandlerRBAC(t *testing.T) {
	// Non-admin org member (member role, not org_admin/admin) should be denied writes.
	memberCtx := gwMiddleware.WithAdminOrgAccess(context.Background(), []string{"org-a"}, false)
	memberCtx = gwMiddleware.WithAdminOrgRoles(memberCtx, map[string]string{"org-a": "member"})

	gh := NewGuardrailHandler(nil, nil)
	gReq := httptest.NewRequest(http.MethodPost, "/api/v1/guardrails/rules", strings.NewReader(`{"organization_id":"org-a","name":"test","category":"blacklist","action":"block","patterns":["secret"]}`))
	gRec := httptest.NewRecorder()
	gh.Create(gRec, gReq.WithContext(memberCtx))
	if gRec.Code != http.StatusForbidden {
		t.Errorf("GuardrailHandler.Create as member: expected 403, got %d (%s)", gRec.Code, gRec.Body.String())
	}

	mh := NewModelHandler(nil)
	mReq := httptest.NewRequest(http.MethodPost, "/api/v1/models", strings.NewReader(`{"organization_id":"org-a","provider_id":"p1","provider_model_id":"gpt-5.2","display_name":"GPT 5.2"}`))
	mRec := httptest.NewRecorder()
	mh.Create(mRec, mReq.WithContext(memberCtx))
	if mRec.Code != http.StatusForbidden {
		t.Errorf("ModelHandler.Create as member: expected 403, got %d (%s)", mRec.Code, mRec.Body.String())
	}

	wh := NewWebhookHandler(nil, nil)
	wReq := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks", strings.NewReader(`{"organization_id":"org-a","name":"hook","url":"https://example.com/hook"}`))
	wRec := httptest.NewRecorder()
	wh.Create(wRec, wReq.WithContext(memberCtx))
	if wRec.Code != http.StatusForbidden {
		t.Errorf("WebhookHandler.Create as member: expected 403, got %d (%s)", wRec.Code, wRec.Body.String())
	}

	r := chi.NewRouter()
	r.Delete("/api/v1/guardrails/rules/{id}", gh.Delete)
	r.Delete("/api/v1/models/{id}", mh.Delete)

	gDelReq := httptest.NewRequest(http.MethodDelete, "/api/v1/guardrails/rules/r1?organization_id=org-a", nil)
	gDelRec := httptest.NewRecorder()
	r.ServeHTTP(gDelRec, gDelReq.WithContext(memberCtx))
	if gDelRec.Code != http.StatusForbidden {
		t.Errorf("GuardrailHandler.Delete as member: expected 403, got %d (%s)", gDelRec.Code, gDelRec.Body.String())
	}

	mDelReq := httptest.NewRequest(http.MethodDelete, "/api/v1/models/m1?organization_id=org-a", nil)
	mDelRec := httptest.NewRecorder()
	r.ServeHTTP(mDelRec, mDelReq.WithContext(memberCtx))
	if mDelRec.Code != http.StatusForbidden {
		t.Errorf("ModelHandler.Delete as member: expected 403, got %d (%s)", mDelRec.Code, mDelRec.Body.String())
	}
}

func TestProviderHandler_OutboundProxyMasking(t *testing.T) {
	orig := &domainProvider.Provider{
		ID:      "p1",
		OrgID:   "org-a",
		Name:    "Corp Proxy Provider",
		BaseURL: "https://api.openai.com/v1",
		Metadata: map[string]any{
			gatewayProvider.MetadataOutboundProxy: "http://proxyuser:supersecret@proxy.internal:8080",
			"region":                              "us-east-1",
		},
	}

	sanitized := sanitizeProviderForResponse(orig)
	gotProxy, _ := sanitized.Metadata[gatewayProvider.MetadataOutboundProxy].(string)
	if strings.Contains(gotProxy, "supersecret") {
		t.Fatalf("proxy password leaked in sanitized provider response: %q", gotProxy)
	}
	if gotProxy != "http://proxyuser:***@proxy.internal:8080" {
		t.Errorf("unexpected masked proxy URL: %q", gotProxy)
	}
	// Original struct must remain untouched for runtime factory resolution.
	if origProxy := orig.Metadata[gatewayProvider.MetadataOutboundProxy].(string); !strings.Contains(origProxy, "supersecret") {
		t.Errorf("sanitizeProviderForResponse mutated original metadata map: %q", origProxy)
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
	h := NewAuditHandler(nil, nil)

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

func TestProjectHandlerValidation(t *testing.T) {
	h := NewProjectHandler(nil)

	req := httptest.NewRequest("POST", "/api/v1/projects", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for missing name, got %d", res.StatusCode)
	}

	req2 := httptest.NewRequest("POST", "/api/v1/projects", bytes.NewReader([]byte(`{"name":"search"}`)))
	rec2 := httptest.NewRecorder()
	h.Create(rec2, req2)
	if res := rec2.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without admin context, got %d", res.StatusCode)
	}
}

func TestAuditExport_RequiresPlatformAdmin(t *testing.T) {
	h := NewAuditHandler(nil, nil)

	req := httptest.NewRequest("GET", "/api/v1/audit/export", nil)
	rec := httptest.NewRecorder()
	h.Export(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 without platform admin, got %d", res.StatusCode)
	}

	req2 := httptest.NewRequest("GET", "/api/v1/audit/export", nil)
	ctx := gwMiddleware.WithAdminOrgAccess(context.Background(), nil, true)
	rec2 := httptest.NewRecorder()
	h.Export(rec2, req2.WithContext(ctx))
	res := rec2.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for platform admin, got %d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Errorf("expected csv content type, got %q", ct)
	}
	body, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(body), "created_at,actor_user_id") {
		t.Errorf("expected csv header row, got %q", string(body))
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

func TestProviderDiscoverAndSyncValidation(t *testing.T) {
	h := NewProviderHandler(nil)

	req := httptest.NewRequest("GET", "/api/v1/providers//models/discover", nil)
	rec := httptest.NewRecorder()
	h.DiscoverModels(rec, req)
	if res := rec.Result(); res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 when provider id missing on discover, got %d", res.StatusCode)
	}

	reqSync := httptest.NewRequest("POST", "/api/v1/providers//models/sync", nil)
	recSync := httptest.NewRecorder()
	h.SyncModels(recSync, reqSync)
	if res := recSync.Result(); res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 when provider id missing on sync, got %d", res.StatusCode)
	}
}
