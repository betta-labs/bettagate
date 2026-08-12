package logger

import (
	"strings"

	"go.uber.org/zap/zapcore"
)

var defaultSensitiveKeys = map[string]struct{}{
	"api_key":       {},
	"apikey":        {},
	"authorization": {},
	"auth":          {},
	"secret":        {},
	"access_token":  {},
	"token":         {},
	"password":      {},
	"key_hash":      {},
	"bearer":        {},
}

const RedactedPlaceholder = "***REDACTED***"

// MaskSecret masks sensitive values, preserving first 4 and last 4 characters if long enough.
func MaskSecret(secret string) string {
	if len(secret) == 0 {
		return ""
	}
	if len(secret) <= 8 {
		return RedactedPlaceholder
	}
	return secret[:4] + "..." + secret[len(secret)-4:]
}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	if _, ok := defaultSensitiveKeys[k]; ok {
		return true
	}
	for sensitive := range defaultSensitiveKeys {
		if strings.Contains(k, sensitive) {
			return true
		}
	}
	return false
}

// RedactField transforms a field if its key is deemed sensitive.
func RedactField(field zapcore.Field) zapcore.Field {
	if isSensitiveKey(field.Key) {
		if field.Type == zapcore.StringType {
			field.String = MaskSecret(field.String)
		} else {
			field.Type = zapcore.StringType
			field.String = RedactedPlaceholder
		}
	}
	return field
}

// RedactFields transforms a slice of fields.
func RedactFields(fields []zapcore.Field) []zapcore.Field {
	if len(fields) == 0 {
		return fields
	}
	redacted := make([]zapcore.Field, len(fields))
	for i, f := range fields {
		redacted[i] = RedactField(f)
	}
	return redacted
}

// RedactingCore wraps an existing zapcore.Core to enforce PII / Secret redaction.
type RedactingCore struct {
	zapcore.Core
}

func NewRedactingCore(core zapcore.Core) zapcore.Core {
	return &RedactingCore{Core: core}
}

func (c *RedactingCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	return c.Core.Write(ent, RedactFields(fields))
}

func (c *RedactingCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *RedactingCore) With(fields []zapcore.Field) zapcore.Core {
	return &RedactingCore{Core: c.Core.With(RedactFields(fields))}
}
