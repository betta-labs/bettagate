// Package redisclient provides a lightweight, zero-dependency Redis RESP
// client shared by gateway infrastructure (rate limiting, circuit state,
// semantic cache).
package redisclient

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Client is a minimal Redis client supporting raw RESP commands. It keeps a
// single connection, serializes commands, and fails fast (150ms) so callers
// can degrade gracefully when Redis is unavailable.
type Client struct {
	addr    string
	timeout time.Duration
	mu      sync.Mutex
	conn    net.Conn
}

func NewClient(addr string) *Client {
	if addr == "" {
		return nil
	}
	return &Client{
		addr:    addr,
		timeout: 150 * time.Millisecond,
	}
}

func (c *Client) getConn() (net.Conn, error) {
	if c.conn != nil {
		return c.conn, nil
	}
	conn, err := net.DialTimeout("tcp", c.addr, c.timeout)
	if err != nil {
		return nil, err
	}
	c.conn = conn
	return conn, nil
}

func (c *Client) closeConn() {
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

// Do executes a raw Redis command using the RESP protocol and returns the raw
// response payload. On a Redis error reply (-ERR) it returns an error.
func (c *Client) Do(args ...string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	conn, err := c.getConn()
	if err != nil {
		return "", err
	}

	_ = conn.SetDeadline(time.Now().Add(c.timeout))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("*%d\r\n", len(args)))
	for _, arg := range args {
		sb.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(arg), arg))
	}

	if _, err := conn.Write([]byte(sb.String())); err != nil {
		c.closeConn()
		return "", err
	}

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		c.closeConn()
		return "", err
	}

	res := string(buf[:n])
	if strings.HasPrefix(res, "-") {
		return "", fmt.Errorf("redis error: %s", strings.TrimSpace(res))
	}
	return res, nil
}

// ParseBulkString extracts the payload from a Redis bulk-string reply
// (e.g. "$12\r\nhello world\r\n"). ok=false when the reply is not a bulk
// string (nil reply, integer, error).
func ParseBulkString(res string) (string, bool) {
	if !strings.HasPrefix(res, "$") {
		return "", false
	}
	rest := strings.TrimPrefix(res, "$")
	idx := strings.Index(rest, "\r\n")
	if idx < 0 {
		return "", false
	}
	length, err := strconv.Atoi(rest[:idx])
	if err != nil || length < 0 {
		return "", false
	}
	body := rest[idx+2:]
	if length == 0 {
		return "", true
	}
	body = strings.TrimSuffix(body, "\r\n")
	return body, true
}
