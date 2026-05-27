package generator

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"

	"github.com/kiry163/buildkit/internal/manifest"
	"github.com/kiry163/buildkit/internal/scaffold"
	"github.com/kiry163/buildkit/internal/spec"
)

type Options struct {
	Tidy       bool
	TidyRunner func(dir string) error
}

type templateData struct {
	spec.ProjectSpec
	GoDeps []manifest.GoDep
}

func Generate(s spec.ProjectSpec, scaffoldRoot string) error {
	return GenerateWithOptions(s, scaffoldRoot, Options{})
}

func GenerateWithOptions(s spec.ProjectSpec, scaffoldRoot string, opts Options) error {
	moduleNames, err := scaffold.ResolveModuleNames(s)
	if err != nil {
		return err
	}

	modules := make([]manifest.Module, 0, len(moduleNames))
	goDeps := make([]manifest.GoDep, 0)
	for _, name := range moduleNames {
		modulePath := filepath.Join(scaffoldRoot, name, "module.yaml")
		m, err := manifest.Load(modulePath)
		if err != nil {
			return err
		}
		modules = append(modules, m)
		goDeps = append(goDeps, m.GoDeps...)
	}

	data := templateData{
		ProjectSpec: s,
		GoDeps:      dedupeGoDeps(goDeps),
	}

	for _, m := range modules {
		for _, file := range m.Files {
			srcPath := filepath.Join(scaffoldRoot, m.Name, file.Src)
			destPath := filepath.Join(s.OutputDir, file.Dest)
			if err := renderFile(srcPath, destPath, data); err != nil {
				return fmt.Errorf("render %s: %w", file.Dest, err)
			}
		}
	}

	if opts.Tidy {
		runner := opts.TidyRunner
		if runner == nil {
			runner = runGoModTidy
		}
		if err := runner(s.OutputDir); err != nil {
			return fmt.Errorf("go mod tidy: %w", err)
		}
	}

	return nil
}

func renderFile(srcPath, destPath string, data any) error {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}

	tmpl, err := template.New(filepath.Base(srcPath)).Parse(string(raw))
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}

	return os.WriteFile(destPath, buf.Bytes(), 0o644)
}

func dedupeGoDeps(deps []manifest.GoDep) []manifest.GoDep {
	seen := make(map[string]bool, len(deps))
	result := make([]manifest.GoDep, 0, len(deps))
	for _, dep := range deps {
		if dep.Module == "" || seen[dep.Module] {
			continue
		}
		seen[dep.Module] = true
		result = append(result, dep)
	}
	return result
}

func runGoModTidy(dir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
