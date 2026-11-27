package redisclient

import "testing"

func TestParseOptions(t *testing.T) {
	if opts, err := ParseOptions("", "", 0, 0); err != nil || opts != nil {
		t.Fatalf("expected nil options for empty addr, got (%v, %v)", opts, err)
	}

	opts1, err := ParseOptions("localhost:6379", "secret", 2, 32)
	if err != nil {
		t.Fatalf("ParseOptions host:port failed: %v", err)
	}
	if opts1.Addr != "localhost:6379" || opts1.Password != "secret" || opts1.DB != 2 || opts1.PoolSize != 32 {
		t.Errorf("unexpected host:port options: %+v", opts1)
	}

	opts2, err := ParseOptions("rediss://:pass123@redis.prod.internal:6380/3", "", 0, 0)
	if err != nil {
		t.Fatalf("ParseOptions rediss URL failed: %v", err)
	}
	if opts2.Addr != "redis.prod.internal:6380" || opts2.Password != "pass123" || opts2.DB != 3 || opts2.TLSConfig == nil {
		t.Errorf("unexpected rediss URL options: %+v", opts2)
	}
}
