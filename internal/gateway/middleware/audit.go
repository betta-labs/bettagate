package middleware

import (
	"context"
	"net/http"
	"strings"
)

// AuditEvent describes a control-plane mutation for the audit trail.
type AuditEvent struct {
	ActorUserID  string
	ActorRole    string
	Action       string
	ResourceType string
	ResourceID   string
	Detail       map[string]any
}

// AuditRecorder persists an audit event (implementations should be
// non-blocking; failures must not affect the request).
type AuditRecorder func(ctx context.Context, evt *AuditEvent)

// statusWriter captures the response status code.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// AuditMiddleware records successful mutating control-plane requests (POST,
// PUT, PATCH, DELETE) after they complete. Run it after authentication so the
// actor identity is available.
func AuditMiddleware(record AuditRecorder) func(http.Handler) http.Handler {
	if record == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}

			rec := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			if rec.status < 200 || rec.status >= 300 {
				return
			}

			resourceType, resourceID := resourceForPath(r.URL.Path)
			record(r.Context(), &AuditEvent{
				ActorUserID:  AdminUserIDFromContext(r.Context()),
				ActorRole:    AdminRoleFromContext(r.Context()),
				Action:       actionForMethod(r.Method),
				ResourceType: resourceType,
				ResourceID:   resourceID,
				Detail: map[string]any{
					"method": r.Method,
					"path":   r.URL.Path,
					"query":  r.URL.RawQuery,
				},
			})
		})
	}
}

func actionForMethod(method string) string {
	switch method {
	case http.MethodPost:
		return "create"
	case http.MethodPut, http.MethodPatch:
		return "update"
	case http.MethodDelete:
		return "delete"
	default:
		return strings.ToLower(method)
	}
}

// resourceForPath maps /api/v1/<resource>[/{id}] to (type, id).
func resourceForPath(path string) (string, string) {
	trimmed := strings.TrimPrefix(path, "/api/v1/")
	parts := strings.Split(trimmed, "/")
	if len(parts) == 0 || parts[0] == "" {
		return "unknown", ""
	}

	resourceType := parts[0]
	switch resourceType {
	case "providers":
		resourceType = "provider"
	case "api-keys":
		resourceType = "api_key"
	case "routing":
		resourceType = "routing_rule"
	case "organizations":
		resourceType = "organization"
	case "applications":
		resourceType = "application"
	case "guardrails":
		resourceType = "guardrail"
	case "webhooks":
		resourceType = "webhook"
	case "models":
		resourceType = "model"
	case "budgets":
		resourceType = "budget"
	}

	resourceID := ""
	if len(parts) >= 2 {
		resourceID = parts[1]
		if len(parts) >= 3 && (parts[1] == "members" || parts[1] == "rules") {
			resourceID = parts[2]
		} else if resourceID == "rules" || resourceID == "members" || resourceID == "test" {
			resourceID = ""
		}
	}
	return resourceType, resourceID
}
