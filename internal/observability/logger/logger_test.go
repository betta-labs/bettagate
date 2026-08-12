package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestContextExtraction(t *testing.T) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, RequestIDKey, "req-12345")
	ctx = context.WithValue(ctx, OrgIDKey, "org-abc")

	fields := ExtractContextFields(ctx)
	if len(fields) != 2 {
		t.Fatalf("expected 2 context fields, got %d", len(fields))
	}

	foundReqID := false
	foundOrgID := false
	for _, f := range fields {
		if f.Key == "request_id" && f.String == "req-12345" {
			foundReqID = true
		}
		if f.Key == "org_id" && f.String == "org-abc" {
			foundOrgID = true
		}
	}

	if !foundReqID || !foundOrgID {
		t.Errorf("failed to extract expected fields from context")
	}
}

func TestRedaction(t *testing.T) {
	tests := []struct {
		key      string
		val      string
		expected string
	}{
		{"api_key", "sk-betta-1234567890", "sk-b...7890"},
		{"authorization", "Bearer secret_token_1234", "Bear...1234"},
		{"password", "short", RedactedPlaceholder},
		{"normal_key", "normal_val", "normal_val"},
	}

	for _, tt := range tests {
		field := RedactField(zap.String(tt.key, tt.val))
		if isSensitiveKey(tt.key) {
			if field.String == tt.val {
				t.Errorf("expected key %s to be redacted, but remained %s", tt.key, field.String)
			}
		} else {
			if field.String != tt.expected {
				t.Errorf("expected non-sensitive key %s to remain %s, got %s", tt.key, tt.expected, field.String)
			}
		}
	}
}

func TestRedactCoreJSONOutput(t *testing.T) {
	var buf bytes.Buffer
	encoderConfig := zapcore.EncoderConfig{
		MessageKey: "msg",
		LevelKey:   "level",
		EncodeTime: zapcore.ISO8601TimeEncoder,
	}

	core := NewRedactingCore(zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(&buf),
		zapcore.DebugLevel,
	))

	testLogger := zap.New(core)
	testLogger.Info("test message",
		zap.String("api_key", "sk-live-secretkey123456"),
		zap.String("user", "alice"),
	)

	output := buf.String()
	if strings.Contains(output, "sk-live-secretkey123456") {
		t.Fatalf("output leaked raw api_key secret: %s", output)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to parse log JSON: %v", err)
	}

	if parsed["user"] != "alice" {
		t.Errorf("expected user alice, got %v", parsed["user"])
	}
}

func TestGlobalLogger(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Development = false
	l, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}

	SetGlobal(l)
	ctx := context.WithValue(context.Background(), RequestIDKey, "test-req-id")

	Info(ctx, "hello enterprise logger", String("env", "test"), Err(errors.New("sample error")))
}
