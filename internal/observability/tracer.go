package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/betta-labs/bettagate/internal/observability/logger"
)

type traceContextKey string

const (
	TraceIDContextKey      traceContextKey = "trace_id"
	SpanIDContextKey       traceContextKey = "span_id"
	ParentSpanIDContextKey traceContextKey = "parent_span_id"

	W3CTraceParentHeader = "traceparent"
	W3CTraceStateHeader  = "tracestate"
)

// otelSpanKey stores the active OpenTelemetry span in the request context so
// EndSpan can finish it and so nested spans become children automatically.
type otelSpanKey struct{}

// otelConfigured is true once a real OTLP exporter/tracer provider is set up.
// Until then all tracing helpers fall back to the hand-rolled W3C context
// propagation used for structured logging.
var otelConfigured atomic.Bool

// TraceSpan is the lightweight span representation kept for logging/tests.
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

// ExtractTraceContext extracts or initializes W3C TraceContext from an HTTP
// request. When OpenTelemetry is configured, the remote span context is also
// placed into ctx so the first StartSpan creates a proper child of the caller.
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
				if otelConfigured.Load() {
					if tid, err := trace.TraceIDFromHex(parts[1]); err == nil {
						if sid, err := trace.SpanIDFromHex(parts[2]); err == nil {
							sc := trace.NewSpanContext(trace.SpanContextConfig{
								TraceID:    tid,
								SpanID:     sid,
								TraceFlags: trace.FlagsSampled,
							})
							ctx = trace.ContextWithRemoteSpanContext(ctx, sc)
						}
					}
				}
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

	traceparent := "00-" + traceID + "-" + spanID + "-01"
	req.Header.Set(W3CTraceParentHeader, traceparent)
}

// StartSpan creates a child span. With OpenTelemetry configured this is a real
// exported span; otherwise it falls back to the lightweight TraceSpan used for
// structured logging.
func StartSpan(ctx context.Context, spanName string) (context.Context, *TraceSpan) {
	if ctx == nil {
		ctx = context.Background()
	}

	if otelConfigured.Load() {
		parentSC := trace.SpanContextFromContext(ctx)
		tracer := otel.GetTracerProvider().Tracer("bettagate")
		ctx, otelSpan := tracer.Start(ctx, spanName)
		sc := otelSpan.SpanContext()
		traceID := sc.TraceID().String()
		spanID := sc.SpanID().String()
		parentSpanID := ""
		if parentSC.IsValid() && parentSC.HasSpanID() {
			parentSpanID = parentSC.SpanID().String()
		}

		ctx = context.WithValue(ctx, TraceIDContextKey, traceID)
		ctx = context.WithValue(ctx, logger.TraceIDKey, traceID)
		ctx = context.WithValue(ctx, SpanIDContextKey, spanID)
		if parentSpanID != "" {
			ctx = context.WithValue(ctx, ParentSpanIDContextKey, parentSpanID)
		}
		ctx = context.WithValue(ctx, otelSpanKey{}, otelSpan)

		return ctx, &TraceSpan{
			TraceID:      traceID,
			SpanID:       spanID,
			ParentSpanID: parentSpanID,
			Name:         spanName,
		}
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

// EndSpan finishes the active OpenTelemetry span (no-op in fallback mode).
func EndSpan(ctx context.Context) {
	if ctx == nil {
		return
	}
	if s, ok := ctx.Value(otelSpanKey{}).(trace.Span); ok {
		s.End()
	}
}

// EndSpanWithError finishes the active span, recording err as a span error.
func EndSpanWithError(ctx context.Context, err error) {
	if ctx == nil {
		return
	}
	if s, ok := ctx.Value(otelSpanKey{}).(trace.Span); ok {
		if err != nil {
			s.RecordError(err)
			s.SetStatus(codes.Error, err.Error())
		}
		s.End()
	}
}

// SetSpanAttribute attaches a key/value attribute to the active span (no-op
// when OpenTelemetry is not configured).
func SetSpanAttribute(ctx context.Context, key string, value any) {
	if ctx == nil {
		return
	}
	s, ok := ctx.Value(otelSpanKey{}).(trace.Span)
	if !ok {
		return
	}
	switch v := value.(type) {
	case string:
		s.SetAttributes(attribute.String(key, v))
	case int:
		s.SetAttributes(attribute.Int(key, v))
	case int64:
		s.SetAttributes(attribute.Int64(key, v))
	case float64:
		s.SetAttributes(attribute.Float64(key, v))
	case bool:
		s.SetAttributes(attribute.Bool(key, v))
	}
}

// AddSpanEvent records a named event (e.g. "circuit_breaker_open") on the
// active span with string attributes (no-op when tracing is not configured).
func AddSpanEvent(ctx context.Context, name string, attrs map[string]string) {
	if ctx == nil || name == "" {
		return
	}
	s, ok := ctx.Value(otelSpanKey{}).(trace.Span)
	if !ok {
		return
	}
	kv := make([]attribute.KeyValue, 0, len(attrs))
	for k, v := range attrs {
		kv = append(kv, attribute.String(k, v))
	}
	s.AddEvent(name, trace.WithAttributes(kv...))
}

// InitTracer initializes the OpenTelemetry tracer provider with an OTLP HTTP
// exporter. Configuration is read from BG_OTEL_EXPORTER_OTLP_ENDPOINT or the
// standard OTEL_EXPORTER_OTLP_ENDPOINT. When no endpoint is configured the
// returned shutdown func is a no-op and tracing falls back to log-only
// propagation (safe for local development).
func InitTracer(ctx context.Context) func() {
	endpoint := strings.TrimSpace(os.Getenv("BG_OTEL_EXPORTER_OTLP_ENDPOINT"))
	if endpoint == "" {
		endpoint = strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	}
	if endpoint == "" {
		return func() {}
	}
	return initTracerWithEndpoint(ctx, endpoint)
}

func initTracerWithEndpoint(ctx context.Context, endpoint string) func() {
	opts := []otlptracehttp.Option{otlptracehttp.WithTimeout(10 * time.Second)}
	switch {
	case strings.HasPrefix(endpoint, "http://"):
		opts = append(opts, otlptracehttp.WithEndpoint(strings.TrimPrefix(endpoint, "http://")), otlptracehttp.WithInsecure())
	case strings.HasPrefix(endpoint, "https://"):
		opts = append(opts, otlptracehttp.WithEndpoint(strings.TrimPrefix(endpoint, "https://")))
	default:
		opts = append(opts, otlptracehttp.WithEndpoint(endpoint), otlptracehttp.WithInsecure())
	}

	exporter, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		return func() {}
	}
	return initTracerWithExporter(ctx, exporter)
}

func initTracerWithExporter(ctx context.Context, exporter sdktrace.SpanExporter) func() {
	res := resource.NewSchemaless(
		attribute.String("service.name", "bettagate"),
		attribute.String("service.version", "0.1.0"),
	)
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter, sdktrace.WithBatchTimeout(5*time.Second)),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)
	otelConfigured.Store(true)

	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = tp.Shutdown(shutdownCtx)
	}
}
