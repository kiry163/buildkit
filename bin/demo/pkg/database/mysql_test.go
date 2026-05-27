package database

import (
	"testing"
	"time"

	"demo/internal/config"
)

func TestBuildDSNUsesStructuredMySQLConfig(t *testing.T) {
	dsn := buildDSN(config.MySQLConfig{
		Host:     "127.0.0.1",
		Port:     3306,
		Username: "root",
		Password: "secret",
		Database: "demo",
	})

	want := "root:secret@tcp(127.0.0.1:3306)/demo?parseTime=true&loc=Local"
	if dsn != want {
		t.Fatalf("expected %q, got %q", want, dsn)
	}
}

func TestPoolConfigKeepsConfiguredValues(t *testing.T) {
	cfg := config.MySQLConfig{
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
	}

	pool := poolConfig(cfg)

	if pool.maxIdleConns != 10 {
		t.Fatalf("expected max idle conns 10, got %d", pool.maxIdleConns)
	}
	if pool.maxOpenConns != 100 {
		t.Fatalf("expected max open conns 100, got %d", pool.maxOpenConns)
	}
	if pool.connMaxLifetime != time.Hour {
		t.Fatalf("expected conn max lifetime 1h, got %s", pool.connMaxLifetime)
	}
}
