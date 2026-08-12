package routing

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RedisClient is a lightweight, zero-dependency Redis RESP client.
type RedisClient struct {
	addr    string
	timeout time.Duration
	mu      sync.Mutex
	conn    net.Conn
}

func NewRedisClient(addr string) *RedisClient {
	if addr == "" {
		return nil
	}
	return &RedisClient{
		addr:    addr,
		timeout: 150 * time.Millisecond,
	}
}

func (c *RedisClient) getConn() (net.Conn, error) {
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

func (c *RedisClient) closeConn() {
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

// Do executes a raw Redis command using RESP protocol.
func (c *RedisClient) Do(args ...string) (string, error) {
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

	buf := make([]byte, 1024)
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

// RedisDistributedStore manages distributed rate limits & circuit state in Redis.
type RedisDistributedStore struct {
	client   *RedisClient
	rpmLimit int
}

var _ CircuitStateStore = (*RedisDistributedStore)(nil)

func NewRedisDistributedStore(redisAddr string, rpmLimit int) *RedisDistributedStore {
	return &RedisDistributedStore{
		client:   NewRedisClient(redisAddr),
		rpmLimit: rpmLimit,
	}
}

func (s *RedisDistributedStore) Limit() int {
	return s.rpmLimit
}

func (s *RedisDistributedStore) Allow(key string) (bool, int, time.Duration) {
	if s.client == nil {
		return true, s.rpmLimit, 60 * time.Second
	}

	now := time.Now()
	minuteKey := fmt.Sprintf("bettagate:ratelimit:rpm:%s:%d", key, now.Unix()/60)

	res, err := s.client.Do("INCR", minuteKey)
	if err != nil {
		// Graceful fallback on Redis failure: allow request
		return true, s.rpmLimit, 60 * time.Second
	}

	// Set TTL on key creation
	lines := strings.Split(res, "\r\n")
	valStr := ""
	for _, l := range lines {
		if strings.HasPrefix(l, ":") {
			valStr = strings.TrimPrefix(l, ":")
			break
		}
	}

	count, _ := strconv.Atoi(valStr)
	if count == 1 {
		_, _ = s.client.Do("EXPIRE", minuteKey, "120")
	}

	remaining := s.rpmLimit - count
	if remaining < 0 {
		remaining = 0
	}

	resetIn := time.Duration(60-now.Second()) * time.Second
	if resetIn <= 0 {
		resetIn = time.Second
	}

	allowed := count <= s.rpmLimit
	return allowed, remaining, resetIn
}

// SetCircuitCooldown records an upstream provider cooldown in Redis.
func (s *RedisDistributedStore) SetCircuitCooldown(providerID string, durationSeconds int) error {
	if s.client == nil {
		return nil
	}
	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	_, err := s.client.Do("SET", key, "open", "EX", strconv.Itoa(durationSeconds))
	return err
}

// IsCircuitOpen implements CircuitStateStore: the circuit is open while the
// cooldown key exists. On Redis failure it returns false so local state wins.
func (s *RedisDistributedStore) IsCircuitOpen(providerID string) bool {
	return s.IsCircuitInCooldown(providerID)
}

// RecordCircuitOpen implements CircuitStateStore by persisting the open state
// with a TTL equal to the cooldown window.
func (s *RedisDistributedStore) RecordCircuitOpen(providerID string, cooldown time.Duration) {
	_ = s.SetCircuitCooldown(providerID, int(cooldown.Seconds()))
}

// ResetCircuit implements CircuitStateStore by clearing the shared open state.
func (s *RedisDistributedStore) ResetCircuit(providerID string) {
	if s.client == nil {
		return
	}
	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	_, _ = s.client.Do("DEL", key)
}

// IsCircuitInCooldown checks if provider is currently circuit-broken in Redis.
func (s *RedisDistributedStore) IsCircuitInCooldown(providerID string) bool {
	if s.client == nil {
		return false
	}
	key := fmt.Sprintf("bettagate:circuit:cooldown:%s", providerID)
	res, err := s.client.Do("EXISTS", key)
	if err != nil {
		return false
	}
	return strings.Contains(res, ":1")
}
