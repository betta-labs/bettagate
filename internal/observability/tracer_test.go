package observability

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestExtractTraceContextFromHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/v1/chat/completions", nil)
	traceID := "4bf92f3577b34da6a3ce929d0e0e4736"
	parentSpanID := "00f067aa0ba902b7"
	req.Header.Set("traceparent", "00-"+traceID+"-"+parentSpanID+"-01")

	ctx, span := ExtractTraceContext(context.Background(), req)

	if span.TraceID != traceID {
		t.Errorf("expected TraceID %s, got %s", traceID, span.TraceID)
	}

	if span.ParentSpanID != parentSpanID {
		t.Errorf("expected ParentSpanID %s, got %s", parentSpanID, span.ParentSpanID)
	}

	extractedTraceID, _ := ctx.Value(TraceIDContextKey).(string)
	if extractedTraceID != traceID {
		t.Errorf("expected context TraceID %s, got %s", traceID, extractedTraceID)
	}
}

func TestInjectTraceContext(t *testing.T) {
	ctx, span := ExtractTraceContext(context.Background(), nil)
	outReq := httptest.NewRequest("POST", "https://api.openai.com/v1/chat/completions", nil)

	InjectTraceContext(ctx, outReq)

	traceparent := outReq.Header.Get(W3CTraceParentHeader)
	if traceparent == "" {
		t.Fatalf("expected traceparent header to be injected")
	}

	if !strings.Contains(traceparent, span.TraceID) {
		t.Errorf("expected traceparent to contain TraceID %s, got %s", span.TraceID, traceparent)
	}
}

func TestStartChildSpan(t *testing.T) {
	ctx, parentSpan := ExtractTraceContext(context.Background(), nil)
	childCtx, childSpan := StartSpan(ctx, "provider_chat_call")

	if childSpan.TraceID != parentSpan.TraceID {
		t.Errorf("expected child span TraceID to match parent %s, got %s", parentSpan.TraceID, childSpan.TraceID)
	}

	if childSpan.ParentSpanID != parentSpan.SpanID {
		t.Errorf("expected child ParentSpanID to be parent SpanID %s, got %s", parentSpan.SpanID, childSpan.ParentSpanID)
	}

	if childSpan.SpanID == parentSpan.SpanID {
		t.Errorf("expected child SpanID to be newly generated, got same as parent")
	}

	_ = childCtx
}

func TestStartSpan_ExportsRealSpans(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	// Synchronous exporter so spans are visible immediately after EndSpan.
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	otel.SetTracerProvider(tp)
	otelConfigured.Store(true)
	defer func() {
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		otelConfigured.Store(false)
		_ = tp.Shutdown(context.Background())
	}()

	ctx, parent := StartSpan(context.Background(), "gateway.test")
	childCtx, child := StartSpan(ctx, "provider.chat_execution")

	if child.TraceID != parent.TraceID {
		t.Errorf("child trace id mismatch: %s vs %s", child.TraceID, parent.TraceID)
	}
	if child.ParentSpanID != parent.SpanID {
		t.Errorf("child parent span id mismatch: got %s want %s", child.ParentSpanID, parent.SpanID)
	}

	EndSpan(childCtx)
	EndSpan(ctx)

	// Synchronous exporter: spans are visible immediately.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if spans := exporter.GetSpans(); len(spans) == 2 {
			names := map[string]bool{}
			for _, s := range spans {
				names[s.Name] = true
			}
			if !names["gateway.test"] || !names["provider.chat_execution"] {
				t.Fatalf("unexpected span names: %v", names)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("expected 2 exported spans, got %d", len(exporter.GetSpans()))
}

func TestSpanAttributesAndEvents(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	otel.SetTracerProvider(tp)
	otelConfigured.Store(true)
	defer func() {
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		otelConfigured.Store(false)
		_ = tp.Shutdown(context.Background())
	}()

	ctx, _ := StartSpan(context.Background(), "gateway.test")
	SetSpanAttribute(ctx, "model", "gpt-4o")
	SetSpanAttribute(ctx, "attempt", 2)
	AddSpanEvent(ctx, "failover_triggered", map[string]string{"provider": "p1"})
	EndSpan(ctx)

	spans := exporter.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	span := spans[0]
	attrs := map[string]any{}
	for _, a := range span.Attributes {
		attrs[string(a.Key)] = a.Value.AsInterface()
	}
	if attrs["model"] != "gpt-4o" || attrs["attempt"] != int64(2) {
		t.Errorf("attributes mismatch: %+v", attrs)
	}
	if len(span.Events) != 1 || span.Events[0].Name != "failover_triggered" {
		t.Errorf("events mismatch: %+v", span.Events)
	}
}
