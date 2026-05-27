package logger

import (
	"bytes"
	"strings"
	"testing"

	"demo/internal/config"
)

func TestNewWritesJSONWithConfiguredLevelAndTimeFormat(t *testing.T) {
	var out bytes.Buffer
	log := New(config.LogConfig{
		Level:  "debug",
		Format: "json",
	}, &out)

	log.Debug().Msg("debug enabled")

	line := out.String()
	if !strings.Contains(line, `"level":"debug"`) {
		t.Fatalf("expected debug level log, got %q", line)
	}
	if !strings.Contains(line, `"message":"debug enabled"`) {
		t.Fatalf("expected log message, got %q", line)
	}
	if !strings.Contains(line, `"time":"`) {
		t.Fatalf("expected time field, got %q", line)
	}
}

func TestNewFiltersBelowConfiguredLevel(t *testing.T) {
	var out bytes.Buffer
	log := New(config.LogConfig{
		Level:  "warn",
		Format: "json",
	}, &out)

	log.Info().Msg("hidden")
	log.Warn().Msg("visible")

	line := out.String()
	if strings.Contains(line, "hidden") {
		t.Fatalf("expected info log to be filtered, got %q", line)
	}
	if !strings.Contains(line, "visible") {
		t.Fatalf("expected warn log to be written, got %q", line)
	}
}

func TestNewWritesConsoleWithReadableTimeFormat(t *testing.T) {
	var out bytes.Buffer
	log := New(config.LogConfig{
		Level:  "info",
		Format: "console",
	}, &out)

	log.Info().Msg("console log")

	line := out.String()
	if !strings.Contains(line, "console log") {
		t.Fatalf("expected console message, got %q", line)
	}
	if !strings.Contains(line, "/") {
		t.Fatalf("expected formatted date in console output, got %q", line)
	}
}
