package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/auth"
	domainAPIKey "github.com/betta-labs/bettagate/internal/domain/apikey"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

const (
	ContextKeyOrgID     contextKey = "org_id"
	ContextKeyProjectID contextKey = "project_id"
	ContextKeyAppID     contextKey = "app_id"
	ContextKeyAPIKeyID  contextKey = "api_key_id"
	ContextKeyAPIKey    contextKey = "api_key"
)

// APIKeyLookupFunc retrieves an APIKey entity by its SHA-256 hash.
// Provided by the repository layer at wiring time.
type APIKeyLookupFunc func(ctx context.Context, hash string) (*domainAPIKey.APIKey, error)

// AuthMiddleware validates the Bearer API Key on every data-plane request.
//
// Flow:
//  1. Extract "Bearer <key>" from Authorization header.
//  2. Hash the raw key with SHA-256.
//  3. Look up the key in the repository by hash.
//  4. Verify status == "active" and key is not expired.
//  5. Inject OrgID, ProjectID, AppID, APIKeyID into request context.
func AuthMiddleware(lookup APIKeyLookupFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" || r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
				next.ServeHTTP(w, r)
				return
			}

			rawKey := extractBearerToken(r)
			if rawKey == "" {
				normalize.WriteError(w, r, http.StatusUnauthorized,
					"authentication_error", "missing API key", "missing_api_key")
				return
			}

			if err := auth.ValidateKeyFormat(rawKey); err != nil {
				normalize.WriteError(w, r, http.StatusUnauthorized,
					"authentication_error", "invalid API key format", "invalid_api_key")
				return
			}

			hash := auth.HashAPIKey(rawKey)

			apiKey, err := lookup(r.Context(), hash)
			if err != nil || apiKey == nil {
				normalize.WriteError(w, r, http.StatusUnauthorized,
					"authentication_error", "invalid or unknown API key", "invalid_api_key")
				return
			}

			if apiKey.Status != "active" {
				normalize.WriteError(w, r, http.StatusUnauthorized,
					"authentication_error", "API key is revoked or disabled", "revoked_api_key")
				return
			}

			if apiKey.ExpiresAt != nil && time.Now().After(*apiKey.ExpiresAt) {
				normalize.WriteError(w, r, http.StatusUnauthorized,
					"authentication_error", "API key has expired", "api_key_expired")
				return
			}

			// Inject org context values
			ctx := r.Context()
			ctx = context.WithValue(ctx, ContextKeyOrgID, apiKey.OrgID)
			ctx = context.WithValue(ctx, ContextKeyAPIKeyID, apiKey.ID)
			ctx = context.WithValue(ctx, ContextKeyAPIKey, apiKey)
			if apiKey.AppID != nil {
				ctx = context.WithValue(ctx, ContextKeyAppID, *apiKey.AppID)
			}
			if apiKey.ProjectID != nil {
				ctx = context.WithValue(ctx, ContextKeyProjectID, *apiKey.ProjectID)
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OrgIDFromContext extracts the organization ID from the request context.
func OrgIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyOrgID).(string)
	return v
}

// ProjectIDFromContext extracts the project ID from the request context (may be empty).
func ProjectIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyProjectID).(string)
	return v
}

// APIKeyIDFromContext extracts the API key ID from the request context.
func APIKeyIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyAPIKeyID).(string)
	return v
}

// AppIDFromContext extracts the application ID from the request context (may be empty).
func AppIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyAppID).(string)
	return v
}

// APIKeyFromContext extracts the API key entity from the request context.
func APIKeyFromContext(ctx context.Context) *domainAPIKey.APIKey {
	v, _ := ctx.Value(ContextKeyAPIKey).(*domainAPIKey.APIKey)
	return v
}

// WithAPIKey injects the API key entity into the context (useful for testing and pipeline simulation).
func WithAPIKey(ctx context.Context, apiKey *domainAPIKey.APIKey) context.Context {
	return context.WithValue(ctx, ContextKeyAPIKey, apiKey)
}

func extractBearerToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
