package logger

import (
	"context"
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger *Logger
	once         sync.Once
)

type Config struct {
	Level           string   `json:"level"`
	Development     bool     `json:"development"`
	EnableRedaction bool     `json:"enable_redaction"`
	OutputPaths     []string `json:"output_paths"`
}

func DefaultConfig() Config {
	return Config{
		Level:           "info",
		Development:     true,
		EnableRedaction: true,
		OutputPaths:     []string{"stdout"},
	}
}

type Logger struct {
	raw         *zap.Logger
	atomicLevel zap.AtomicLevel
}

func init() {
	// Initialize fallback global logger
	defaultLog, _ := New(DefaultConfig())
	globalLogger = defaultLog
}

// New creates a new enterprise Logger instance based on Config.
func New(cfg Config) (*Logger, error) {
	atomicLevel := zap.NewAtomicLevelAt(parseLevel(cfg.Level))

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var encoder zapcore.Encoder
	if cfg.Development {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	} else {
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	ws := zapcore.Lock(os.Stdout)
	core := zapcore.NewCore(encoder, ws, atomicLevel)

	if cfg.EnableRedaction {
		core = NewRedactingCore(core)
	}

	rawLogger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))

	return &Logger{
		raw:         rawLogger,
		atomicLevel: atomicLevel,
	}, nil
}

// Init initializes and sets the global logger instance.
func Init(cfg Config) (*Logger, error) {
	var err error
	once.Do(func() {
		var l *Logger
		l, err = New(cfg)
		if err == nil {
			globalLogger = l
		}
	})
	return globalLogger, err
}

// L returns the global Logger instance.
func L() *Logger {
	return globalLogger
}

// SetGlobal sets the global Logger instance manually.
func SetGlobal(l *Logger) {
	if l != nil {
		globalLogger = l
	}
}

// SetLevel dynamically changes the log level at runtime.
func (l *Logger) SetLevel(level string) {
	l.atomicLevel.SetLevel(parseLevel(level))
}

// Raw returns the underlying *zap.Logger.
func (l *Logger) Raw() *zap.Logger {
	return l.raw
}

// With returns a child logger with additional fields.
func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{
		raw:         l.raw.With(fields...),
		atomicLevel: l.atomicLevel,
	}
}

// WithContext returns a child logger populated with tracking fields from context.
func (l *Logger) WithContext(ctx context.Context) *Logger {
	fields := ExtractContextFields(ctx)
	if len(fields) == 0 {
		return l
	}
	return l.With(fields...)
}

// Sync flushes buffered log entries.
func (l *Logger) Sync() error {
	if l == nil || l.raw == nil {
		return nil
	}
	return l.raw.Sync()
}

func (l *Logger) Debug(msg string, fields ...zap.Field) {
	l.raw.Debug(msg, fields...)
}

func (l *Logger) Info(msg string, fields ...zap.Field) {
	l.raw.Info(msg, fields...)
}

func (l *Logger) Warn(msg string, fields ...zap.Field) {
	l.raw.Warn(msg, fields...)
}

func (l *Logger) Error(msg string, fields ...zap.Field) {
	l.raw.Error(msg, fields...)
}

func (l *Logger) Fatal(msg string, fields ...zap.Field) {
	l.raw.Fatal(msg, fields...)
}

// Package-level global helper functions (Context-aware)

func Debug(ctx context.Context, msg string, fields ...zap.Field) {
	FromContext(ctx).Debug(msg, fields...)
}

func Info(ctx context.Context, msg string, fields ...zap.Field) {
	FromContext(ctx).Info(msg, fields...)
}

func Warn(ctx context.Context, msg string, fields ...zap.Field) {
	FromContext(ctx).Warn(msg, fields...)
}

func Error(ctx context.Context, msg string, fields ...zap.Field) {
	FromContext(ctx).Error(msg, fields...)
}

func Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	FromContext(ctx).Fatal(msg, fields...)
}

func parseLevel(s string) zapcore.Level {
	switch s {
	case "debug":
		return zapcore.DebugLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

// Structured Field Constructors for convenience and type safety

func String(k, v string) zap.Field                 { return zap.String(k, v) }
func Int(k string, v int) zap.Field                { return zap.Int(k, v) }
func Int64(k string, v int64) zap.Field            { return zap.Int64(k, v) }
func Float64(k string, v float64) zap.Field        { return zap.Float64(k, v) }
func Duration(k string, v time.Duration) zap.Field { return zap.Duration(k, v) }
func Err(err error) zap.Field                      { return zap.Error(err) }
func Any(k string, v interface{}) zap.Field        { return zap.Any(k, v) }
func Masked(k, v string) zap.Field                 { return zap.String(k, MaskSecret(v)) }
