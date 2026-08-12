package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"

)

var (
	ErrInvalidConfig = errors.New("invalid configuration")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("config validation error: field '%s': %s", e.Field, e.Message)
}

// Validate performs fail-fast structural and business rule validations on Config.
func (c *Config) Validate() error {
	if c == nil {
		return &ValidationError{Field: "Config", Message: "config instance is nil"}
	}

	// Validate App Env
	switch c.App.Env {
	case "development", "staging", "production", "test":
	default:
		return &ValidationError{
			Field:   "App.Env",
			Message: fmt.Sprintf("must be one of 'development', 'staging', 'production', 'test', got '%s'", c.App.Env),
		}
	}

	// Validate Server GatewayAddr
	if err := validateAddr("Server.GatewayAddr", c.Server.GatewayAddr); err != nil {
		return err
	}

	// Validate Server AdminAddr
	if err := validateAddr("Server.AdminAddr", c.Server.AdminAddr); err != nil {
		return err
	}

	if c.Server.ShutdownTimeout <= 0 {
		return &ValidationError{
			Field:   "Server.ShutdownTimeout",
			Message: "shutdown_timeout must be greater than 0",
		}
	}

	// Validate Database
	if c.Database.URL == "" {
		return &ValidationError{
			Field:   "Database.URL",
			Message: "database url must not be empty",
		}
	}

	if c.Database.MaxOpenConns <= 0 {
		return &ValidationError{
			Field:   "Database.MaxOpenConns",
			Message: "max_open_conns must be greater than 0",
		}
	}

	if c.Database.MaxIdleConns <= 0 {
		return &ValidationError{
			Field:   "Database.MaxIdleConns",
			Message: "max_idle_conns must be greater than 0",
		}
	}

	// Validate Log Level
	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		return &ValidationError{
			Field:   "Log.Level",
			Message: fmt.Sprintf("must be one of 'debug', 'info', 'warn', 'error', got '%s'", c.Log.Level),
		}
	}

	// Validate Security MasterSecret in production
	if c.App.Env == "production" {
		if len(c.Security.MasterSecret) < 32 {
			return &ValidationError{
				Field:   "Security.MasterSecret",
				Message: "master_secret in production must be at least 32 characters long",
			}
		}
	}

	return nil
}

func validateAddr(fieldName, addr string) error {
	if addr == "" {
		return &ValidationError{Field: fieldName, Message: "address must not be empty"}
	}

	// Handle :port format
	if addr[0] == ':' {
		portStr := addr[1:]
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return &ValidationError{Field: fieldName, Message: fmt.Sprintf("invalid port '%s'", portStr)}
		}
		return nil
	}

	// Handle host:port format
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return &ValidationError{Field: fieldName, Message: fmt.Sprintf("invalid host:port address '%s': %v", addr, err)}
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return &ValidationError{Field: fieldName, Message: fmt.Sprintf("invalid port '%s'", portStr)}
	}

	return nil
}
