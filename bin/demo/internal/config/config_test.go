package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestLoadFileReadsStructuredServiceConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	raw := []byte(`
app:
  name: demo

server:
  port: 8080

log:
  level: debug
  format: console

mysql:
  host: 127.0.0.1
  port: 3306
  username: root
  password: password
  database: demo
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 1h

redis:
  host: 127.0.0.1
  port: 6379
  password: secret
  db: 1
`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	if cfg.App.Name != "demo" {
		t.Fatalf("expected app name demo, got %q", cfg.App.Name)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("expected server port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Log.Level != "debug" {
		t.Fatalf("expected log level debug, got %q", cfg.Log.Level)
	}
	if cfg.Log.Format != "console" {
		t.Fatalf("expected log format console, got %q", cfg.Log.Format)
	}
	if cfg.MySQL.Host != "127.0.0.1" || cfg.MySQL.Port != 3306 {
		t.Fatalf("expected mysql host/port, got %s:%d", cfg.MySQL.Host, cfg.MySQL.Port)
	}
	if cfg.MySQL.Username != "root" || cfg.MySQL.Password != "password" || cfg.MySQL.Database != "demo" {
		t.Fatalf("expected mysql credentials to load, got %#v", cfg.MySQL)
	}
	if cfg.MySQL.MaxIdleConns != 10 || cfg.MySQL.MaxOpenConns != 100 {
		t.Fatalf("expected mysql pool settings to load, got %#v", cfg.MySQL)
	}
	if cfg.MySQL.ConnMaxLifetime != time.Hour {
		t.Fatalf("expected conn max lifetime 1h, got %s", cfg.MySQL.ConnMaxLifetime)
	}
	if cfg.Redis.Host != "127.0.0.1" || cfg.Redis.Port != 6379 {
		t.Fatalf("expected redis host/port, got %s:%d", cfg.Redis.Host, cfg.Redis.Port)
	}
	if cfg.Redis.Password != "secret" || cfg.Redis.DB != 1 {
		t.Fatalf("expected redis auth settings to load, got %#v", cfg.Redis)
	}
}

func TestLoadFileReturnsReadError(t *testing.T) {
	_, err := LoadFile(filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatal("expected missing config file to return an error")
	}
}

func TestConfigStructsUseMapstructureTags(t *testing.T) {
	assertMapstructureTags(t, reflect.TypeOf(Config{}))
	assertMapstructureTags(t, reflect.TypeOf(AppConfig{}))
	assertMapstructureTags(t, reflect.TypeOf(ServerConfig{}))
	assertMapstructureTags(t, reflect.TypeOf(LogConfig{}))
	assertMapstructureTags(t, reflect.TypeOf(MySQLConfig{}))
	assertMapstructureTags(t, reflect.TypeOf(RedisConfig{}))
}

func assertMapstructureTags(t *testing.T, typ reflect.Type) {
	t.Helper()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Tag.Get("mapstructure") == "" {
			t.Fatalf("%s.%s is missing mapstructure tag", typ.Name(), field.Name)
		}
	}
}
