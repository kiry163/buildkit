package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiry163/buildkit/internal/spec"
)

func TestRenderCreatesBaseFiles(t *testing.T) {
	dir := t.TempDir()
	s := spec.ProjectSpec{
		Name:      "demo",
		Module:    "demo",
		Type:      spec.TypeCLI,
		OutputDir: filepath.Join(dir, "demo"),
	}

	if err := Generate(s, filepath.Join("..", "..", "scaffolds")); err != nil {
		t.Fatalf("generate: %v", err)
	}

	if _, err := os.Stat(filepath.Join(s.OutputDir, "go.mod")); err != nil {
		t.Fatalf("expected go.mod to exist: %v", err)
	}
}

func TestGenerateHTTPProject(t *testing.T) {
	dir := t.TempDir()
	s := spec.ProjectSpec{
		Name:      "demo",
		Module:    "demo",
		Type:      spec.TypeHTTP,
		OutputDir: filepath.Join(dir, "demo"),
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

	if err := Generate(s, filepath.Join("..", "..", "scaffolds")); err != nil {
		t.Fatalf("generate http: %v", err)
	}

	wantFiles := []string{
		"go.mod",
		"configs/config.yaml",
		"cmd/server/main.go",
		"internal/bootstrap/app.go",
		"internal/handler/health.go",
		"internal/router/router.go",
		"pkg/logger/logger.go",
		"pkg/database/mysql.go",
		"pkg/cache/redis.go",
		"Dockerfile",
		"Makefile",
	}

	for _, rel := range wantFiles {
		if _, err := os.Stat(filepath.Join(s.OutputDir, rel)); err != nil {
			t.Fatalf("expected %s: %v", rel, err)
		}
	}
}

func TestGenerateHTTPProjectOmitsRedisDependencyWhenRedisDisabled(t *testing.T) {
	dir := t.TempDir()
	s := spec.ProjectSpec{
		Name:      "demo",
		Module:    "demo",
		Type:      spec.TypeHTTP,
		OutputDir: filepath.Join(dir, "demo"),
		HTTP: &spec.HTTPOptions{
			Framework: "gin",
			Config:    "viper-yaml",
			Logger:    "zerolog",
			Database:  "gorm-mysql",
			Redis:     false,
			Docker:    false,
			Makefile:  false,
		},
	}

	if err := Generate(s, filepath.Join("..", "..", "scaffolds")); err != nil {
		t.Fatalf("generate http: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(s.OutputDir, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	content := string(data)
	if strings.Contains(content, "github.com/redis/go-redis/v9") {
		t.Fatalf("expected redis dependency to be omitted, got:\n%s", content)
	}
	if !strings.Contains(content, "github.com/gin-gonic/gin") {
		t.Fatalf("expected gin dependency, got:\n%s", content)
	}
}

func TestGenerateWithOptionsRunsTidyWhenEnabled(t *testing.T) {
	dir := t.TempDir()
	s := spec.ProjectSpec{
		Name:      "demo-cli",
		Module:    "demo-cli",
		Type:      spec.TypeCLI,
		OutputDir: filepath.Join(dir, "demo-cli"),
	}

	var tidyDir string
	err := GenerateWithOptions(s, filepath.Join("..", "..", "scaffolds"), Options{
		Tidy: true,
		TidyRunner: func(dir string) error {
			tidyDir = dir
			return nil
		},
	})
	if err != nil {
		t.Fatalf("generate with options: %v", err)
	}
	if tidyDir != s.OutputDir {
		t.Fatalf("expected tidy to run in %q, got %q", s.OutputDir, tidyDir)
	}
}

func TestGenerateWithOptionsSkipsTidyWhenDisabled(t *testing.T) {
	dir := t.TempDir()
	s := spec.ProjectSpec{
		Name:      "demo-cli",
		Module:    "demo-cli",
		Type:      spec.TypeCLI,
		OutputDir: filepath.Join(dir, "demo-cli"),
	}

	called := false
	err := GenerateWithOptions(s, filepath.Join("..", "..", "scaffolds"), Options{
		Tidy: false,
		TidyRunner: func(dir string) error {
			called = true
			return nil
		},
	})
	if err != nil {
		t.Fatalf("generate with options: %v", err)
	}
	if called {
		t.Fatalf("expected tidy runner not to be called")
	}
}

func TestGenerateCLIProject(t *testing.T) {
	dir := t.TempDir()
	s := spec.ProjectSpec{
		Name:      "demo-cli",
		Module:    "demo-cli",
		Type:      spec.TypeCLI,
		OutputDir: filepath.Join(dir, "demo-cli"),
	}

	if err := Generate(s, filepath.Join("..", "..", "scaffolds")); err != nil {
		t.Fatalf("generate cli: %v", err)
	}

	wantFiles := []string{
		"go.mod",
		"main.go",
		"cmd/root.go",
		"cmd/version.go",
		"Makefile",
	}

	for _, rel := range wantFiles {
		if _, err := os.Stat(filepath.Join(s.OutputDir, rel)); err != nil {
			t.Fatalf("expected %s: %v", rel, err)
		}
	}
}
