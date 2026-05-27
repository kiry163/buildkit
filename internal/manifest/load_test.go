package manifest

import (
	"path/filepath"
	"testing"
)

func TestLoadModuleManifest(t *testing.T) {
	path := filepath.Join("..", "..", "scaffolds", "base", "module.yaml")
	m, err := Load(path)
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	if m.Name != "base" {
		t.Fatalf("expected base manifest, got %q", m.Name)
	}
}

func TestLoadModuleManifestIncludesGoDependencies(t *testing.T) {
	path := filepath.Join("..", "..", "scaffolds", "app-cli", "module.yaml")
	m, err := Load(path)
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	if len(m.GoDeps) != 1 {
		t.Fatalf("expected 1 go dependency, got %d", len(m.GoDeps))
	}
	if m.GoDeps[0].Module != "github.com/spf13/cobra" {
		t.Fatalf("expected cobra dependency, got %q", m.GoDeps[0].Module)
	}
}
