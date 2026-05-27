package spec

import "testing"

func TestApplyDefaultsUsesBuildkitDemoWhenNameMissing(t *testing.T) {
	s := ProjectSpec{}
	ApplyDefaults(&s)

	if s.Name != "buildkit-demo" {
		t.Fatalf("expected default name buildkit-demo, got %q", s.Name)
	}
	if s.Module != "buildkit-demo" {
		t.Fatalf("expected default module buildkit-demo, got %q", s.Module)
	}
	if s.OutputDir != "buildkit-demo" {
		t.Fatalf("expected default output buildkit-demo, got %q", s.OutputDir)
	}
}

func TestValidateRejectsUnsupportedHTTPFramework(t *testing.T) {
	s := ProjectSpec{
		Name:      "demo",
		Module:    "demo",
		Type:      TypeHTTP,
		OutputDir: "demo",
		HTTP: &HTTPOptions{
			Framework: "chi",
			Config:    "viper-yaml",
			Logger:    "zerolog",
			Database:  "gorm-mysql",
		},
	}

	if err := Validate(s); err == nil {
		t.Fatalf("expected validation error for unsupported framework")
	}
}
