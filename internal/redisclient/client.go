// Package redisclient provides a pooled, production-ready Redis client
// wrapping github.com/redis/go-redis/v9 with fail-fast timeouts so gateway
// data-plane features (distributed rate limiting, TPM, concurrency leases,
// circuit state, spend counters, and semantic cache) degrade gracefully when
// Redis is temporarily unreachable.
package redisclient

import (
	"context"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	defaultPoolSize     = 50
	defaultMinIdleConns = 5
	defaultDialTimeout  = 200 * time.Millisecond
	defaultIOTimeout    = 200 * time.Millisecond
)

// Client wraps a pooled go-redis Universal/Client instance.
type Client struct {
	rdb *redis.Client
}

// ParseOptions constructs go-redis Options from either a redis:// / rediss://
// URL or a plain host:port address, applying fast fail timeouts and pool sizing.
func ParseOptions(addrOrURL, password string, db, poolSize int) (*redis.Options, error) {
	addrOrURL = strings.TrimSpace(addrOrURL)
	if addrOrURL == "" {
		return nil, nil
	}

	var opts *redis.Options
	if strings.HasPrefix(addrOrURL, "redis://") || strings.HasPrefix(addrOrURL, "rediss://") {
		parsed, err := redis.ParseURL(addrOrURL)
		if err != nil {
			return nil, err
		}
		opts = parsed
	} else {
		opts = &redis.Options{
			Addr: addrOrURL,
		}
	}

	if password != "" && opts.Password == "" {
		opts.Password = password
	}
	if db > 0 && opts.DB == 0 {
		opts.DB = db
	}
	if poolSize <= 0 {
		poolSize = defaultPoolSize
	}
	opts.PoolSize = poolSize
	if opts.MinIdleConns == 0 {
		opts.MinIdleConns = defaultMinIdleConns
	}
	opts.DialTimeout = defaultDialTimeout
	opts.ReadTimeout = defaultIOTimeout
	opts.WriteTimeout = defaultIOTimeout
	opts.MaxRetries = 1
	return opts, nil
}

// NewClient initializes a pooled Redis client from a URL or host:port.
// Returns nil if addrOrURL is empty or invalid.
func NewClient(addrOrURL string) *Client {
	return NewClientWithConfig(addrOrURL, "", 0, defaultPoolSize)
}

// NewClientWithConfig initializes a pooled Redis client with explicit config overrides.
func NewClientWithConfig(addrOrURL, password string, db, poolSize int) *Client {
	opts, err := ParseOptions(addrOrURL, password, db, poolSize)
	if err != nil || opts == nil {
		return nil
	}
	return &Client{rdb: redis.NewClient(opts)}
}

// Raw returns the underlying pooled *redis.Client for typed commands & Lua scripts.
func (c *Client) Raw() *redis.Client {
	if c == nil {
		return nil
	}
	return c.rdb
}

// Ping verifies Redis connectivity within a short deadline.
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Ping(ctx).Err()
}

// Close releases pooled connections cleanly on gateway shutdown.
func (c *Client) Close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}
