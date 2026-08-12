package logger

import (
	"context"

	"go.uber.org/zap"
)

type contextKey string

const (
	RequestIDKey contextKey = "request_id"
	TraceIDKey   contextKey = "trace_id"
	OrgIDKey     contextKey = "org_id"
	AppIDKey     contextKey = "app_id"
)

type loggerContextKey struct{}

// IntoContext injects a Logger instance into the context.
func IntoContext(ctx context.Context, l *Logger) context.Context {
	return context.WithValue(ctx, loggerContextKey{}, l)
}

// FromContext retrieves the Logger from context if present, or returns the global logger enriched with context attributes.
func FromContext(ctx context.Context) *Logger {
	if ctx == nil {
		return L()
	}

	if l, ok := ctx.Value(loggerContextKey{}).(*Logger); ok && l != nil {
		return l.WithContext(ctx)
	}

	return L().WithContext(ctx)
}

// ExtractContextFields extracts common tracking fields from context.Context.
func ExtractContextFields(ctx context.Context) []zap.Field {
	if ctx == nil {
		return nil
	}

	var fields []zap.Field

	if reqID, ok := ctx.Value(RequestIDKey).(string); ok && reqID != "" {
		fields = append(fields, zap.String("request_id", reqID))
	} else if reqID, ok := ctx.Value("request_id").(string); ok && reqID != "" {
		fields = append(fields, zap.String("request_id", reqID))
	}

	if traceID, ok := ctx.Value(TraceIDKey).(string); ok && traceID != "" {
		fields = append(fields, zap.String("trace_id", traceID))
	} else if traceID, ok := ctx.Value("trace_id").(string); ok && traceID != "" {
		fields = append(fields, zap.String("trace_id", traceID))
	}

	if orgID, ok := ctx.Value(OrgIDKey).(string); ok && orgID != "" {
		fields = append(fields, zap.String("org_id", orgID))
	} else if orgID, ok := ctx.Value("org_id").(string); ok && orgID != "" {
		fields = append(fields, zap.String("org_id", orgID))
	}

	if appID, ok := ctx.Value(AppIDKey).(string); ok && appID != "" {
		fields = append(fields, zap.String("app_id", appID))
	} else if appID, ok := ctx.Value("app_id").(string); ok && appID != "" {
		fields = append(fields, zap.String("app_id", appID))
	}

	return fields
}
