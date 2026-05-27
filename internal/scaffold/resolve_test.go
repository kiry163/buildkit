package scaffold

import (
	"testing"

	"github.com/kiry163/buildkit/internal/spec"
)

func TestResolveHTTPModulesIncludesSelectedFeatures(t *testing.T) {
	s := spec.ProjectSpec{
		Name:      "demo",
		Module:    "demo",
		Type:      spec.TypeHTTP,
		OutputDir: "demo",
		HTTP: &spec.HTTPOptions{
			Framework: "gin",
			Config:    "viper-yaml",
			Logger:    "zerolog",
			Database:  "gorm-mysql",
			Redis:     true,
			Docker:    true,
			Makefile:  true,
		},
	}

	got, err := ResolveModuleNames(s)
	if err != nil {
		t.Fatalf("resolve modules: %v", err)
	}

	want := []string{
		"base",
		"app-http",
		"http-gin",
		"config-viper-yaml",
		"logger-zerolog",
		"db-gorm-mysql",
		"cache-redis",
		"dev-docker",
		"dev-makefile",
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d modules, got %d: %#v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected module %q at %d, got %q", want[i], i, got[i])
		}
	}
}
