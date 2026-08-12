package observability

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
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
