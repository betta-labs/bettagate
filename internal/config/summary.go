package config

import (
	"encoding/json"
	"net/url"
	"strings"
)

// RedactedSummary generates a safe-to-log JSON representation of the config with secrets masked.
func (c *Config) RedactedSummary() string {
	if c == nil {
		return "{}"
	}

	summary := map[string]interface{}{
		"app": map[string]interface{}{
			"env":     c.App.Env,
			"version": c.App.Version,
		},
		"server": map[string]interface{}{
			"gateway_addr":     c.Server.GatewayAddr,
			"admin_addr":       c.Server.AdminAddr,
			"shutdown_timeout": c.Server.ShutdownTimeout.String(),
		},
		"database": map[string]interface{}{
			"url":                MaskURLSecret(c.Database.URL),
			"max_open_conns":     c.Database.MaxOpenConns,
			"max_idle_conns":     c.Database.MaxIdleConns,
			"conn_max_lifetime": c.Database.ConnMaxLifetime.String(),
		},
		"redis": map[string]interface{}{
			"url":       MaskURLSecret(c.Redis.URL),
			"has_pass":  c.Redis.Password != "",
			"db":        c.Redis.DB,
			"pool_size": c.Redis.PoolSize,
		},
		"log": map[string]interface{}{
			"level":            c.Log.Level,
			"development":      c.Log.Development,
			"enable_redaction": c.Log.EnableRedaction,
		},
		"security": map[string]interface{}{
			"has_master_secret": c.Security.MasterSecret != "",
			"master_secret_len": len(c.Security.MasterSecret),
		},
	}

	bytes, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return "{}"
	}

	return string(bytes)
}

// MaskURLSecret masks user password information in a URI/URL string.
func MaskURLSecret(rawURL string) string {
	if rawURL == "" {
		return ""
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.User == nil {
		return rawURL
	}

	if _, hasPass := parsed.User.Password(); hasPass {
		u := *parsed
		u.User = url.UserPassword(parsed.User.Username(), "REDACTED")
		return strings.Replace(u.String(), ":REDACTED@", ":***REDACTED***@", 1)
	}

	return parsed.String()
}

// MaskSecretString masks plain string secrets.
func MaskSecretString(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "***REDACTED***"
	}
	return s[:4] + "..." + s[len(s)-4:]
}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	return strings.Contains(k, "secret") || strings.Contains(k, "password") || strings.Contains(k, "token") || strings.Contains(k, "key")
}
