package config

import (
	"os"
	"strings"
	"testing"
)

func TestDefaultConfigValid(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected default config to be valid, got: %v", err)
	}
}

func TestEnvOverride(t *testing.T) {
	os.Setenv("BETTAGATE_GATEWAY_ADDR", ":9090")
	os.Setenv("BETTAGATE_LOG_LEVEL", "debug")
	defer func() {
		os.Unsetenv("BETTAGATE_GATEWAY_ADDR")
		os.Unsetenv("BETTAGATE_LOG_LEVEL")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("failed to load config with env override: %v", err)
	}

	if cfg.Server.GatewayAddr != ":9090" {
		t.Errorf("expected GatewayAddr :9090, got %s", cfg.Server.GatewayAddr)
	}
	if cfg.Log.Level != "debug" {
		t.Errorf("expected Log.Level debug, got %s", cfg.Log.Level)
	}
}

func TestValidationFailFast(t *testing.T) {
	tests := []struct {
		name      string
		modifyFn  func(c *Config)
		expectErr bool
	}{
		{
			name: "Invalid App Env",
			modifyFn: func(c *Config) {
				c.App.Env = "invalid_env"
			},
			expectErr: true,
		},
		{
			name: "Invalid Port High",
			modifyFn: func(c *Config) {
				c.Server.GatewayAddr = ":999999"
			},
			expectErr: true,
		},
		{
			name: "Empty DB URL",
			modifyFn: func(c *Config) {
				c.Database.URL = ""
			},
			expectErr: true,
		},
		{
			name: "Invalid Log Level",
			modifyFn: func(c *Config) {
				c.Log.Level = "invalid_log_level"
			},
			expectErr: true,
		},
		{
			name: "Short MasterSecret in Production",
			modifyFn: func(c *Config) {
				c.App.Env = "production"
				c.Security.MasterSecret = "short"
			},
			expectErr: true,
		},
		{
			name: "Valid MasterSecret in Production",
			modifyFn: func(c *Config) {
				c.App.Env = "production"
				c.Security.MasterSecret = "production-master-secret-32-bytes!!"
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.modifyFn(cfg)
			err := cfg.Validate()
			if (err != nil) != tt.expectErr {
				t.Errorf("Validate() error = %v, expectErr %v", err, tt.expectErr)
			}
		})
	}
}

func TestRedactedSummary(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Database.URL = "postgres://user:super_secret_password@localhost:5432/bettagate?sslmode=disable"
	cfg.Security.MasterSecret = "my-super-secret-key-32b-length!"

	summary := cfg.RedactedSummary()

	if strings.Contains(summary, "super_secret_password") {
		t.Fatalf("RedactedSummary leaked database password: %s", summary)
	}

	if strings.Contains(summary, "my-super-secret-key-32b-length!") {
		t.Fatalf("RedactedSummary leaked security master secret: %s", summary)
	}

	if !strings.Contains(summary, "***REDACTED***") {
		t.Errorf("expected summary to contain ***REDACTED*** for DB URL password")
	}
}

func TestMaskURLSecret(t *testing.T) {
	raw := "postgres://admin:p%40ssword123@db.example.com:5432/mydb"
	masked := MaskURLSecret(raw)
	if strings.Contains(masked, "p%40ssword123") {
		t.Fatalf("MaskURLSecret failed to redact password from URL: %s", masked)
	}
	if !strings.Contains(masked, "***REDACTED***") {
		t.Fatalf("MaskURLSecret did not insert ***REDACTED***: %s", masked)
	}
}
