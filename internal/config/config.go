package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	App      AppConfig      `json:"app"`
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Redis    RedisConfig    `json:"redis"`
	Log      LogConfig      `json:"log"`
	Security SecurityConfig `json:"security"`
	Web      WebConfig      `json:"web"`
}

type WebConfig struct {
	URL string `json:"url"` // e.g. "http://localhost:3000"
}

type AppConfig struct {
	Env     string `json:"env"`     // development, staging, production, test
	Version string `json:"version"` // e.g. 0.1.0
}

type ServerConfig struct {
	GatewayAddr     string        `json:"gateway_addr"`     // e.g. ":8080"
	AdminAddr       string        `json:"admin_addr"`       // e.g. ":8081"
	ShutdownTimeout time.Duration `json:"shutdown_timeout"` // e.g. 15s
}

type DatabaseConfig struct {
	URL             string        `json:"url"`
	MaxOpenConns    int           `json:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
}

type RedisConfig struct {
	URL      string `json:"url"`
	Password string `json:"-"`
	DB       int    `json:"db"`
	PoolSize int    `json:"pool_size"`
}

type LogConfig struct {
	Level           string `json:"level"`            // debug, info, warn, error
	Development     bool   `json:"development"`      // true for console, false for json
	EnableRedaction bool   `json:"enable_redaction"` // true to mask PII & secrets
}

type SecurityConfig struct {
	MasterSecret string `json:"-"` // AES-256 key for encrypting provider keys
}

// DefaultConfig returns reasonable default configuration settings for local development.
func DefaultConfig() *Config {
	return &Config{
		App: AppConfig{
			Env:     "development",
			Version: "0.1.0",
		},
		Web: WebConfig{
			URL: "http://localhost:3000",
		},
		Server: ServerConfig{
			GatewayAddr:     ":8080",
			AdminAddr:       ":8081",
			ShutdownTimeout: 15 * time.Second,
		},
		Database: DatabaseConfig{
			URL:             "postgres://bettagate:bettagate@localhost:5432/bettagate?sslmode=disable",
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 1 * time.Hour,
		},
		Redis: RedisConfig{
			URL:      "redis://localhost:6379",
			Password: "",
			DB:       0,
			PoolSize: 50,
		},
		Log: LogConfig{
			Level:           "info",
			Development:     true,
			EnableRedaction: true,
		},
		Security: SecurityConfig{
			MasterSecret: "bettagate-dev-master-secret-32b!",
		},
	}
}

// Load loads configuration from environment variables with fallback defaults and runs fail-fast validation.
func Load() (*Config, error) {
	cfg := DefaultConfig()

	// Environment variable overrides
	if v := getEnv("BG_ENV", "BETTAGATE_ENV", "APP_ENV"); v != "" {
		cfg.App.Env = v
	}

	if v := getEnv("BG_GATEWAY_ADDR", "BETTAGATE_GATEWAY_ADDR", "GATEWAY_PORT"); v != "" {
		if v[0] != ':' && !containsHostPort(v) {
			cfg.Server.GatewayAddr = ":" + v
		} else {
			cfg.Server.GatewayAddr = v
		}
	}

	if v := getEnv("BG_ADMIN_ADDR", "BETTAGATE_ADMIN_ADDR", "ADMIN_PORT"); v != "" {
		if v[0] != ':' && !containsHostPort(v) {
			cfg.Server.AdminAddr = ":" + v
		} else {
			cfg.Server.AdminAddr = v
		}
	}

	if v := getEnv("BG_DATABASE_URL", "BETTAGATE_DB_URL", "DATABASE_URL"); v != "" {
		cfg.Database.URL = v
	}

	if v := getEnv("BG_REDIS_URL", "BETTAGATE_REDIS_URL", "REDIS_URL"); v != "" {
		cfg.Redis.URL = v
	}

	if v := getEnv("BG_LOG_LEVEL", "BETTAGATE_LOG_LEVEL", "LOG_LEVEL"); v != "" {
		cfg.Log.Level = v
	}

	if v := getEnv("BG_LOG_DEV", "BETTAGATE_LOG_DEV", "LOG_DEV"); v != "" {
		cfg.Log.Development = v == "true" || v == "1"
	}

	if v := getEnv("BG_SECURITY_MASTER_SECRET", "BETTAGATE_MASTER_SECRET", "MASTER_SECRET"); v != "" {
		cfg.Security.MasterSecret = v
	}

	if v := getEnv("BG_WEB_URL", "BETTAGATE_WEB_URL", "WEB_URL"); v != "" {
		cfg.Web.URL = v
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration load failed: %w", err)
	}

	return cfg, nil
}

func getEnv(keys ...string) string {
	for _, key := range keys {
		if val := os.Getenv(key); val != "" {
			return val
		}
	}
	return ""
}

func containsHostPort(s string) bool {
	for _, c := range s {
		if c == ':' {
			return true
		}
	}
	return false
}
