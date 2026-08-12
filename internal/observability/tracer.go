package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/observability/logger"
)

type traceContextKey string

const (
	TraceIDContextKey    traceContextKey = "trace_id"
	SpanIDContextKey     traceContextKey = "span_id"
	ParentSpanIDContextKey traceContextKey = "parent_span_id"

	W3CTraceParentHeader = "traceparent"
	W3CTraceStateHeader  = "tracestate"
)

type TraceSpan struct {
	TraceID      string
	SpanID       string
	ParentSpanID string
	Name         string
}

// GenerateTraceID generates a 16-byte W3C compliant random Trace ID (32 hex chars).
func GenerateTraceID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// GenerateSpanID generates an 8-byte W3C compliant random Span ID (16 hex chars).
func GenerateSpanID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ExtractTraceContext extracts or initializes W3C TraceContext from HTTP request.
func ExtractTraceContext(ctx context.Context, r *http.Request) (context.Context, *TraceSpan) {
	if ctx == nil {
		ctx = context.Background()
	}

	var traceID, parentSpanID string

	if r != nil {
		traceparent := r.Header.Get(W3CTraceParentHeader)
		if traceparent != "" {
			parts := strings.Split(traceparent, "-")
			if len(parts) >= 4 && parts[0] == "00" && len(parts[1]) == 32 && len(parts[2]) == 16 {
				traceID = parts[1]
				parentSpanID = parts[2]
			}
		}
	}

	if traceID == "" {
		if val, ok := ctx.Value(TraceIDContextKey).(string); ok && val != "" {
			traceID = val
		} else if val, ok := ctx.Value(logger.TraceIDKey).(string); ok && val != "" {
			traceID = val
		} else {
			traceID = GenerateTraceID()
		}
	}

	spanID := GenerateSpanID()

	ctx = context.WithValue(ctx, TraceIDContextKey, traceID)
	ctx = context.WithValue(ctx, logger.TraceIDKey, traceID)
	ctx = context.WithValue(ctx, SpanIDContextKey, spanID)
	if parentSpanID != "" {
		ctx = context.WithValue(ctx, ParentSpanIDContextKey, parentSpanID)
	}

	span := &TraceSpan{
		TraceID:      traceID,
		SpanID:       spanID,
		ParentSpanID: parentSpanID,
	}

	return ctx, span
}

// InjectTraceContext injects W3C traceparent header into outgoing HTTP request.
func InjectTraceContext(ctx context.Context, req *http.Request) {
	if ctx == nil || req == nil {
		return
	}

	traceID, _ := ctx.Value(TraceIDContextKey).(string)
	spanID, _ := ctx.Value(SpanIDContextKey).(string)

	if traceID == "" {
		traceID = GenerateTraceID()
	}
	if spanID == "" {
		spanID = GenerateSpanID()
	}

	// Format: 00-traceid-spanid-01 (sampled)
	traceparent := fmt.Sprintf("00-%s-%s-01", traceID, spanID)
	req.Header.Set(W3CTraceParentHeader, traceparent)
}

// StartSpan creates a child span context under the given context.
func StartSpan(ctx context.Context, spanName string) (context.Context, *TraceSpan) {
	if ctx == nil {
		ctx = context.Background()
	}

	traceID, _ := ctx.Value(TraceIDContextKey).(string)
	if traceID == "" {
		traceID = GenerateTraceID()
	}

	parentSpanID, _ := ctx.Value(SpanIDContextKey).(string)
	spanID := GenerateSpanID()

	ctx = context.WithValue(ctx, TraceIDContextKey, traceID)
	ctx = context.WithValue(ctx, logger.TraceIDKey, traceID)
	ctx = context.WithValue(ctx, SpanIDContextKey, spanID)
	if parentSpanID != "" {
		ctx = context.WithValue(ctx, ParentSpanIDContextKey, parentSpanID)
	}

	span := &TraceSpan{
		TraceID:      traceID,
		SpanID:       spanID,
		ParentSpanID: parentSpanID,
		Name:         spanName,
	}

	return ctx, span
}

// InitTracer initializes open telemetry tracer provider placeholder.
func InitTracer(ctx context.Context) func() {
	return func() {}
}
