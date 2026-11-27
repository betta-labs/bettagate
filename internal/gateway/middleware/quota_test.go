package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func quotaTestContext(orgID, projectID, appID, keyID string) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, ContextKeyOrgID, orgID)
	if projectID != "" {
		ctx = context.WithValue(ctx, ContextKeyProjectID, projectID)
	}
	if appID != "" {
		ctx = context.WithValue(ctx, ContextKeyAppID, appID)
	}
	if keyID != "" {
		ctx = context.WithValue(ctx, ContextKeyAPIKeyID, keyID)
	}
	return ctx
}

func runQuota(t *testing.T, snap *QuotaSnapshot, orgID, projectID, appID, keyID string) *httptest.ResponseRecorder {
	t.Helper()
	getter := func(_ context.Context, _, _, _, _ string) (*QuotaSnapshot, error) { return snap, nil }
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	handler := QuotaMiddleware(getter)(next)
	req := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req.WithContext(quotaTestContext(orgID, projectID, appID, keyID)))
	return rec
}

func TestQuotaMiddleware_MultiLevelHardLimits(t *testing.T) {
	// Key exceeded -> 429 (even when project/app/org have room).
	rec := runQuota(t, &QuotaSnapshot{
		Key:     &QuotaLevel{Budget: 100, Spend: 105, Set: true},
		App:     &QuotaLevel{Budget: 1000, Spend: 10, Set: true},
		Project: &QuotaLevel{Budget: 5000, Spend: 20, Set: true},
		Org:     &QuotaLevel{Budget: 10000, Spend: 100, Set: true},
	}, "org-1", "proj-1", "app-1", "key-1")
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("key over budget: expected 429, got %d", rec.Code)
	}

	// Key under, app exceeded -> 429.
	rec = runQuota(t, &QuotaSnapshot{
		Key:     &QuotaLevel{Budget: 100, Spend: 10, Set: true},
		App:     &QuotaLevel{Budget: 50, Spend: 51, Set: true},
		Project: &QuotaLevel{Budget: 5000, Spend: 20, Set: true},
		Org:     &QuotaLevel{Budget: 10000, Spend: 100, Set: true},
	}, "org-1", "proj-1", "app-1", "key-1")
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("app over budget: expected 429, got %d", rec.Code)
	}

	// Key/app under, project exceeded -> 429.
	rec = runQuota(t, &QuotaSnapshot{
		Key:     &QuotaLevel{Budget: 100, Spend: 10, Set: true},
		App:     &QuotaLevel{Budget: 500, Spend: 20, Set: true},
		Project: &QuotaLevel{Budget: 1000, Spend: 1200, Set: true},
		Org:     &QuotaLevel{Budget: 10000, Spend: 100, Set: true},
	}, "org-1", "proj-1", "app-1", "key-1")
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("project over budget: expected 429, got %d", rec.Code)
	}

	// Key/app/project under, org exceeded -> 429.
	rec = runQuota(t, &QuotaSnapshot{
		Key: &QuotaLevel{Budget: 100, Spend: 10, Set: true},
		Org: &QuotaLevel{Budget: 50, Spend: 60, Set: true},
	}, "org-1", "", "", "key-1")
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("org over budget: expected 429, got %d", rec.Code)
	}
}

func TestQuotaMiddleware_SoftWarningAndPass(t *testing.T) {
	// Key spend at 85% -> 200 with X-Budget-Warning.
	rec := runQuota(t, &QuotaSnapshot{
		Key:       &QuotaLevel{Budget: 100, Spend: 85, Set: true},
		Org:       &QuotaLevel{Budget: 1000, Spend: 10, Set: true},
		SoftRatio: 0.8,
	}, "org-1", "", "", "key-1")
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 at soft threshold, got %d", rec.Code)
	}
	if rec.Header().Get("X-Budget-Warning") == "" {
		t.Error("expected X-Budget-Warning header at soft threshold")
	}

	// All under soft threshold -> 200 without warning.
	rec = runQuota(t, &QuotaSnapshot{
		Key:       &QuotaLevel{Budget: 100, Spend: 50, Set: true},
		Org:       &QuotaLevel{Budget: 1000, Spend: 10, Set: true},
		SoftRatio: 0.8,
	}, "org-1", "", "", "key-1")
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 under soft threshold, got %d", rec.Code)
	}
	if rec.Header().Get("X-Budget-Warning") != "" {
		t.Error("unexpected X-Budget-Warning header")
	}

	// Nil snapshot disables enforcement.
	rec = runQuota(t, nil, "org-1", "", "", "key-1")
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 with nil snapshot, got %d", rec.Code)
	}
}
