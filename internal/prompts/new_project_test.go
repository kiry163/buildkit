package prompts

import (
	"testing"

	"github.com/kiry163/buildkit/internal/spec"
)

func TestNeedsPromptingWhenModuleMissing(t *testing.T) {
	s := spec.ProjectSpec{Name: "demo"}
	if !NeedsPrompting(s) {
		t.Fatalf("expected prompting when module is missing")
	}
}

func TestNeedsPromptingSkipsWhenHTTPSpecIsComplete(t *testing.T) {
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
		},
	}
	if NeedsPrompting(s) {
		t.Fatalf("expected no prompting for complete http spec")
	}
}
