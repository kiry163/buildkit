package cache

import (
	"testing"

	"demo/internal/config"
)

func TestOptionsUsesStructuredRedisConfig(t *testing.T) {
	opts := options(config.RedisConfig{
		Host:     "127.0.0.1",
		Port:     6379,
		Password: "secret",
		DB:       2,
	})

	if opts.Addr != "127.0.0.1:6379" {
		t.Fatalf("expected redis addr 127.0.0.1:6379, got %q", opts.Addr)
	}
	if opts.Password != "secret" {
		t.Fatalf("expected redis password secret, got %q", opts.Password)
	}
	if opts.DB != 2 {
		t.Fatalf("expected redis db 2, got %d", opts.DB)
	}
}
