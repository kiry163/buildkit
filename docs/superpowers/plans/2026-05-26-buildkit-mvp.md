# Buildkit MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the current `goscaf` implementation with the first working `buildkit` MVP that supports `buildkit new` for HTTP and CLI projects using external scaffold modules, interactive prompts, and flag-driven generation.

**Architecture:** Keep Cobra as the CLI entrypoint, but replace hardcoded generator/template coupling with a normalized `ProjectSpec`, a prompt layer, a manifest-backed scaffold resolver, and file-based template modules under `scaffolds/`. Deliver the HTTP path end to end first, then add the lightweight CLI path on the same generator core.

**Tech Stack:** Go, Cobra, Survey, Viper, YAML manifests, `text/template`

---

## File Map

### Existing files to modify

- `go.mod`
  - Rename module path to `github.com/kiry163/buildkit`
- `main.go`
  - Keep as thin process entrypoint, but import the renamed module path
- `cmd/root.go`
  - Rename product strings from `goscaf` to `buildkit`
  - Set the root command to `buildkit`
- `cmd/init.go`
  - Replace with `new` command implementation
- `cmd/add.go`
  - Keep as reserved command surface, but reduce it to a placeholder or compatibility stub for MVP
- `README.md`
  - Update install and usage examples after the core command path works

### Existing files to remove or stop using

- `internal/config/config.go`
  - Replace current generator config model with spec-driven models
- `internal/prompt/prompt.go`
  - Replace current prompt flow with a spec-filling prompt package
- `internal/generator/generator.go`
  - Replace current string-template generator with manifest/module rendering
- `internal/generator/service.go`
  - Remove current `add service` implementation from MVP scope
- `internal/templates/base.go`
- `internal/templates/server.go`
- `internal/templates/infra.go`
- `internal/templates/devops.go`
  - Remove hardcoded source templates after file-based scaffold modules are in place

### New files to create

- `cmd/new.go`
  - Cobra `new` command with flags, defaults, and dispatch
- `internal/spec/spec.go`
  - Shared `ProjectSpec` model and enums
- `internal/spec/defaults.go`
  - Defaulting helpers for name, module, output directory, and HTTP defaults
- `internal/spec/validate.go`
  - Spec validation for project type and supported option values
- `internal/prompts/new_project.go`
  - Interactive prompt flow for missing fields
- `internal/manifest/module.go`
  - Manifest structs for scaffold modules
- `internal/manifest/load.go`
  - YAML manifest loader
- `internal/scaffold/discovery.go`
  - Locate scaffold modules under `scaffolds/`
- `internal/scaffold/resolve.go`
  - Map `ProjectSpec` to module names, dependencies, and final render order
- `internal/generator/render.go`
  - Render module template files into the target directory
- `internal/generator/generator_test.go`
  - End-to-end generation tests
- `internal/spec/spec_test.go`
  - Defaults and validation tests
- `internal/scaffold/resolve_test.go`
  - Module resolution tests
- `scaffolds/base/module.yaml`
- `scaffolds/base/files/.gitignore.tmpl`
- `scaffolds/base/files/go.mod.tmpl`
- `scaffolds/app-http/module.yaml`
- `scaffolds/app-http/files/cmd/server/main.go.tmpl`
- `scaffolds/app-http/files/internal/bootstrap/app.go.tmpl`
- `scaffolds/app-http/files/internal/handler/health.go.tmpl`
- `scaffolds/app-http/files/internal/router/router.go.tmpl`
- `scaffolds/http-gin/module.yaml`
- `scaffolds/http-gin/files/internal/router/gin.go.tmpl`
- `scaffolds/config-viper-yaml/module.yaml`
- `scaffolds/config-viper-yaml/files/configs/config.yaml.tmpl`
- `scaffolds/config-viper-yaml/files/internal/config/config.go.tmpl`
- `scaffolds/logger-zerolog/module.yaml`
- `scaffolds/logger-zerolog/files/pkg/logger/logger.go.tmpl`
- `scaffolds/db-gorm-mysql/module.yaml`
- `scaffolds/db-gorm-mysql/files/pkg/database/mysql.go.tmpl`
- `scaffolds/cache-redis/module.yaml`
- `scaffolds/cache-redis/files/pkg/cache/redis.go.tmpl`
- `scaffolds/dev-docker/module.yaml`
- `scaffolds/dev-docker/files/Dockerfile.tmpl`
- `scaffolds/dev-makefile/module.yaml`
- `scaffolds/dev-makefile/files/Makefile.tmpl`
- `scaffolds/app-cli/module.yaml`
- `scaffolds/app-cli/files/main.go.tmpl`
- `scaffolds/app-cli/files/cmd/root.go.tmpl`
- `scaffolds/app-cli/files/cmd/version.go.tmpl`

### Optional docs files after code lands

- `docs/superpowers/specs/2026-05-26-buildkit-design.md`
  - Keep as source of truth for architecture
- `README.md`
  - Update command examples, naming, and generated project examples

## Task 1: Rename the Project Surface to Buildkit

**Files:**
- Modify: `go.mod`
- Modify: `main.go`
- Modify: `cmd/root.go`
- Modify: `README.md`
- Test: `go test ./...`

- [ ] **Step 1: Write the failing test**

Create `cmd/root_test.go`:

```go
package cmd

import "testing"

func TestRootCommandUsesBuildkitName(t *testing.T) {
	if rootCmd.Use != "buildkit" {
		t.Fatalf("expected root command name buildkit, got %q", rootCmd.Use)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./cmd -run TestRootCommandUsesBuildkitName -v`
Expected: FAIL with `expected root command name buildkit, got "goscaf"`

- [ ] **Step 3: Write minimal implementation**

Update `go.mod`:

```go
module github.com/kiry163/buildkit
```

Update `main.go`:

```go
package main

import "github.com/kiry163/buildkit/cmd"

func main() {
	cmd.Execute()
}
```

Update the relevant `cmd/root.go` fields:

```go
var rootCmd = &cobra.Command{
	Use:   "buildkit",
	Short: "buildkit - project scaffolder",
	Version: Version,
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./cmd -run TestRootCommandUsesBuildkitName -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go.mod main.go cmd/root.go cmd/root_test.go README.md
git commit -m "refactor: rename cli surface to buildkit"
```

## Task 2: Replace `init` With the `new` Command Skeleton

**Files:**
- Create: `cmd/new.go`
- Modify: `cmd/root.go`
- Remove: `cmd/init.go`
- Modify: `README.md`
- Test: `cmd/new_test.go`

- [ ] **Step 1: Write the failing test**

Create `cmd/new_test.go`:

```go
package cmd

import "testing"

func TestNewCommandRegistered(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"new"})
	if err != nil {
		t.Fatalf("find new command: %v", err)
	}
	if cmd == nil || cmd.Name() != "new" {
		t.Fatalf("expected new command to be registered")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./cmd -run TestNewCommandRegistered -v`
Expected: FAIL because `new` command is not registered

- [ ] **Step 3: Write minimal implementation**

Create `cmd/new.go`:

```go
package cmd

import "github.com/spf13/cobra"

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create a new project scaffold",
	RunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}
```

Delete `cmd/init.go`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./cmd -run TestNewCommandRegistered -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/new.go cmd/new_test.go cmd/root.go README.md
git rm cmd/init.go
git commit -m "feat: add buildkit new command skeleton"
```

## Task 3: Define the Shared Project Spec, Defaults, and Validation

**Files:**
- Create: `internal/spec/spec.go`
- Create: `internal/spec/defaults.go`
- Create: `internal/spec/validate.go`
- Create: `internal/spec/spec_test.go`
- Test: `go test ./internal/spec -v`

- [ ] **Step 1: Write the failing test**

Create `internal/spec/spec_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/spec -v`
Expected: FAIL because `ProjectSpec`, `ApplyDefaults`, and `Validate` do not exist

- [ ] **Step 3: Write minimal implementation**

Create `internal/spec/spec.go`:

```go
package spec

type ProjectType string

const (
	TypeHTTP ProjectType = "http"
	TypeCLI  ProjectType = "cli"
)

type ProjectSpec struct {
	Name      string
	Module    string
	Type      ProjectType
	OutputDir string
	Defaults  bool
	HTTP      *HTTPOptions
	CLI       *CLIOptions
}

type HTTPOptions struct {
	Framework string
	Config    string
	Logger    string
	Database  string
	Redis     bool
	Docker    bool
	Makefile  bool
}

type CLIOptions struct{}
```

Create `internal/spec/defaults.go`:

```go
package spec

func ApplyDefaults(s *ProjectSpec) {
	if s.Name == "" {
		s.Name = "buildkit-demo"
	}
	if s.Module == "" {
		s.Module = s.Name
	}
	if s.OutputDir == "" {
		s.OutputDir = s.Name
	}
	if s.Type == "" {
		s.Type = TypeHTTP
	}
	if s.Type == TypeHTTP && s.HTTP == nil {
		s.HTTP = &HTTPOptions{}
	}
	if s.HTTP != nil {
		if s.HTTP.Framework == "" {
			s.HTTP.Framework = "gin"
		}
		if s.HTTP.Config == "" {
			s.HTTP.Config = "viper-yaml"
		}
		if s.HTTP.Logger == "" {
			s.HTTP.Logger = "zerolog"
		}
		if s.HTTP.Database == "" {
			s.HTTP.Database = "gorm-mysql"
		}
	}
}
```

Create `internal/spec/validate.go`:

```go
package spec

import "fmt"

func Validate(s ProjectSpec) error {
	if s.Name == "" || s.Module == "" || s.OutputDir == "" {
		return fmt.Errorf("name, module, and output directory are required")
	}
	switch s.Type {
	case TypeHTTP:
		if s.HTTP == nil {
			return fmt.Errorf("http options are required")
		}
		if s.HTTP.Framework != "gin" {
			return fmt.Errorf("unsupported http framework %q", s.HTTP.Framework)
		}
		if s.HTTP.Config != "viper-yaml" {
			return fmt.Errorf("unsupported config %q", s.HTTP.Config)
		}
		if s.HTTP.Logger != "zerolog" {
			return fmt.Errorf("unsupported logger %q", s.HTTP.Logger)
		}
		if s.HTTP.Database != "gorm-mysql" {
			return fmt.Errorf("unsupported database %q", s.HTTP.Database)
		}
	case TypeCLI:
		return nil
	default:
		return fmt.Errorf("unsupported project type %q", s.Type)
	}
	return nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/spec -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/spec/spec.go internal/spec/defaults.go internal/spec/validate.go internal/spec/spec_test.go
git commit -m "feat: add normalized project spec"
```

## Task 4: Implement the Interactive Prompt Filler

**Files:**
- Create: `internal/prompts/new_project.go`
- Create: `internal/prompts/new_project_test.go`
- Test: `go test ./internal/prompts -v`

- [ ] **Step 1: Write the failing test**

Create `internal/prompts/new_project_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/prompts -v`
Expected: FAIL because the package and function do not exist

- [ ] **Step 3: Write minimal implementation**

Create `internal/prompts/new_project.go`:

```go
package prompts

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"

	"github.com/kiry163/buildkit/internal/spec"
)

func NeedsPrompting(s spec.ProjectSpec) bool {
	if s.Name == "" || s.Module == "" || s.OutputDir == "" || s.Type == "" {
		return true
	}
	if s.Type == spec.TypeHTTP && s.HTTP != nil {
		return s.HTTP.Framework == "" || s.HTTP.Config == "" || s.HTTP.Logger == "" || s.HTTP.Database == ""
	}
	return false
}

func FillMissing(s spec.ProjectSpec) (spec.ProjectSpec, error) {
	if s.Name == "" {
		s.Name = "buildkit-demo"
	}
	if s.Module == "" {
		if err := survey.AskOne(&survey.Input{
			Message: "Go module:",
			Default: s.Name,
		}, &s.Module, survey.WithValidator(survey.Required)); err != nil {
			return s, fmt.Errorf("ask module: %w", err)
		}
	}
	return s, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/prompts -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/prompts/new_project.go internal/prompts/new_project_test.go
git commit -m "feat: add prompt completion helpers"
```

## Task 5: Add the `new` Command Flags, Defaults, and Spec Assembly

**Files:**
- Modify: `cmd/new.go`
- Create: `cmd/new_test.go`
- Test: `go test ./cmd -run TestBuildSpecFromFlags -v`

- [ ] **Step 1: Write the failing test**

Append to `cmd/new_test.go`:

```go
func TestBuildSpecFromFlagsUsesNameAsDefaultModule(t *testing.T) {
	cmd := newTestNewCommand()
	_ = cmd.Flags().Set("name", "demo")
	_ = cmd.Flags().Set("type", "http")

	s, err := buildSpecFromFlags(cmd)
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	if s.Module != "demo" {
		t.Fatalf("expected module demo, got %q", s.Module)
	}
	if s.OutputDir != "demo" {
		t.Fatalf("expected output demo, got %q", s.OutputDir)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./cmd -run TestBuildSpecFromFlagsUsesNameAsDefaultModule -v`
Expected: FAIL because `buildSpecFromFlags` and `newTestNewCommand` do not exist

- [ ] **Step 3: Write minimal implementation**

Update `cmd/new.go`:

```go
type newFlags struct {
	name        string
	module      string
	projectType string
	output      string
	defaults    bool
	interactive bool
	framework   string
	config      string
	logger      string
	db          string
	redis       bool
	docker      bool
	makefile    bool
}

var newCmdFlags newFlags

func buildSpecFromFlags(cmd *cobra.Command) (spec.ProjectSpec, error) {
	s := spec.ProjectSpec{
		Name:      newCmdFlags.name,
		Module:    newCmdFlags.module,
		Type:      spec.ProjectType(newCmdFlags.projectType),
		OutputDir: newCmdFlags.output,
		Defaults:  newCmdFlags.defaults,
		HTTP: &spec.HTTPOptions{
			Framework: newCmdFlags.framework,
			Config:    newCmdFlags.config,
			Logger:    newCmdFlags.logger,
			Database:  newCmdFlags.db,
			Redis:     newCmdFlags.redis,
			Docker:    newCmdFlags.docker,
			Makefile:  newCmdFlags.makefile,
		},
	}
	spec.ApplyDefaults(&s)
	return s, spec.Validate(s)
}
```

Also register these flags in `init()`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./cmd -run TestBuildSpecFromFlagsUsesNameAsDefaultModule -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/new.go cmd/new_test.go
git commit -m "feat: assemble project spec from new command flags"
```

## Task 6: Add Manifest Parsing for Scaffold Modules

**Files:**
- Create: `internal/manifest/module.go`
- Create: `internal/manifest/load.go`
- Create: `internal/manifest/load_test.go`
- Test: `go test ./internal/manifest -v`

- [ ] **Step 1: Write the failing test**

Create `internal/manifest/load_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/manifest -v`
Expected: FAIL because the package code and test fixture do not exist

- [ ] **Step 3: Write minimal implementation**

Create `internal/manifest/module.go`:

```go
package manifest

type Module struct {
	Name      string       `yaml:"name"`
	Kind      string       `yaml:"kind"`
	Requires  []string     `yaml:"requires"`
	Conflicts []string     `yaml:"conflicts"`
	Files     []ModuleFile `yaml:"files"`
}

type ModuleFile struct {
	Src  string `yaml:"src"`
	Dest string `yaml:"dest"`
}
```

Create `internal/manifest/load.go`:

```go
package manifest

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Module{}, fmt.Errorf("read manifest: %w", err)
	}
	var m Module
	if err := yaml.Unmarshal(data, &m); err != nil {
		return Module{}, fmt.Errorf("unmarshal manifest: %w", err)
	}
	return m, nil
}
```

Create `scaffolds/base/module.yaml`:

```yaml
name: base
kind: core
requires: []
conflicts: []
files:
  - src: files/.gitignore.tmpl
    dest: .gitignore
  - src: files/go.mod.tmpl
    dest: go.mod
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/manifest -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/manifest/module.go internal/manifest/load.go internal/manifest/load_test.go scaffolds/base/module.yaml
git commit -m "feat: add scaffold manifest loader"
```

## Task 7: Implement Scaffold Discovery and Module Resolution

**Files:**
- Create: `internal/scaffold/discovery.go`
- Create: `internal/scaffold/resolve.go`
- Create: `internal/scaffold/resolve_test.go`
- Test: `go test ./internal/scaffold -v`

- [ ] **Step 1: Write the failing test**

Create `internal/scaffold/resolve_test.go`:

```go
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
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/scaffold -v`
Expected: FAIL because `ResolveModuleNames` does not exist

- [ ] **Step 3: Write minimal implementation**

Create `internal/scaffold/resolve.go`:

```go
package scaffold

import (
	"fmt"

	"github.com/kiry163/buildkit/internal/spec"
)

func ResolveModuleNames(s spec.ProjectSpec) ([]string, error) {
	switch s.Type {
	case spec.TypeHTTP:
		names := []string{"base", "app-http", "http-gin", "config-viper-yaml", "logger-zerolog", "db-gorm-mysql"}
		if s.HTTP.Redis {
			names = append(names, "cache-redis")
		}
		if s.HTTP.Docker {
			names = append(names, "dev-docker")
		}
		if s.HTTP.Makefile {
			names = append(names, "dev-makefile")
		}
		return names, nil
	case spec.TypeCLI:
		return []string{"base", "app-cli", "dev-makefile"}, nil
	default:
		return nil, fmt.Errorf("unsupported project type %q", s.Type)
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/scaffold -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/scaffold/resolve.go internal/scaffold/resolve_test.go
git commit -m "feat: resolve scaffold modules from project spec"
```

## Task 8: Implement Template Rendering From File-Based Modules

**Files:**
- Create: `internal/generator/render.go`
- Create: `internal/generator/generator_test.go`
- Create: `scaffolds/base/files/.gitignore.tmpl`
- Create: `scaffolds/base/files/go.mod.tmpl`
- Test: `go test ./internal/generator -v`

- [ ] **Step 1: Write the failing test**

Create `internal/generator/generator_test.go`:

```go
package generator

import (
	"os"
	"path/filepath"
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/generator -v`
Expected: FAIL because `Generate` and scaffold files do not exist

- [ ] **Step 3: Write minimal implementation**

Create `internal/generator/render.go`:

```go
package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/kiry163/buildkit/internal/manifest"
	"github.com/kiry163/buildkit/internal/scaffold"
	"github.com/kiry163/buildkit/internal/spec"
)

func Generate(s spec.ProjectSpec, scaffoldRoot string) error {
	moduleNames, err := scaffold.ResolveModuleNames(s)
	if err != nil {
		return err
	}
	for _, name := range moduleNames {
		modulePath := filepath.Join(scaffoldRoot, name, "module.yaml")
		m, err := manifest.Load(modulePath)
		if err != nil {
			return err
		}
		for _, file := range m.Files {
			srcPath := filepath.Join(scaffoldRoot, name, file.Src)
			destPath := filepath.Join(s.OutputDir, file.Dest)
			if err := renderFile(srcPath, destPath, s); err != nil {
				return fmt.Errorf("render %s: %w", file.Dest, err)
			}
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
```

Create `scaffolds/base/files/go.mod.tmpl`:

```gotemplate
module {{ .Module }}

go 1.25.0
```

Create `scaffolds/base/files/.gitignore.tmpl`:

```text
bin/
.env
.DS_Store
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/generator -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/generator/render.go internal/generator/generator_test.go scaffolds/base/files/.gitignore.tmpl scaffolds/base/files/go.mod.tmpl
git commit -m "feat: render scaffold modules from template files"
```

## Task 9: Build the HTTP Scaffold Modules

**Files:**
- Create: `scaffolds/app-http/module.yaml`
- Create: `scaffolds/app-http/files/cmd/server/main.go.tmpl`
- Create: `scaffolds/app-http/files/internal/bootstrap/app.go.tmpl`
- Create: `scaffolds/app-http/files/internal/handler/health.go.tmpl`
- Create: `scaffolds/app-http/files/internal/router/router.go.tmpl`
- Create: `scaffolds/http-gin/module.yaml`
- Create: `scaffolds/http-gin/files/internal/router/gin.go.tmpl`
- Create: `scaffolds/config-viper-yaml/module.yaml`
- Create: `scaffolds/config-viper-yaml/files/configs/config.yaml.tmpl`
- Create: `scaffolds/config-viper-yaml/files/internal/config/config.go.tmpl`
- Create: `scaffolds/logger-zerolog/module.yaml`
- Create: `scaffolds/logger-zerolog/files/pkg/logger/logger.go.tmpl`
- Create: `scaffolds/db-gorm-mysql/module.yaml`
- Create: `scaffolds/db-gorm-mysql/files/pkg/database/mysql.go.tmpl`
- Create: `scaffolds/cache-redis/module.yaml`
- Create: `scaffolds/cache-redis/files/pkg/cache/redis.go.tmpl`
- Create: `scaffolds/dev-docker/module.yaml`
- Create: `scaffolds/dev-docker/files/Dockerfile.tmpl`
- Create: `scaffolds/dev-makefile/module.yaml`
- Create: `scaffolds/dev-makefile/files/Makefile.tmpl`
- Test: `go test ./internal/generator -run TestGenerateHTTPProject -v`

- [ ] **Step 1: Write the failing test**

Append to `internal/generator/generator_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/generator -run TestGenerateHTTPProject -v`
Expected: FAIL because the HTTP scaffold modules do not exist

- [ ] **Step 3: Write minimal implementation**

Create `scaffolds/app-http/module.yaml`:

```yaml
name: app-http
kind: app
requires: []
conflicts: []
files:
  - src: files/cmd/server/main.go.tmpl
    dest: cmd/server/main.go
  - src: files/internal/bootstrap/app.go.tmpl
    dest: internal/bootstrap/app.go
  - src: files/internal/handler/health.go.tmpl
    dest: internal/handler/health.go
  - src: files/internal/router/router.go.tmpl
    dest: internal/router/router.go
```

Create `scaffolds/config-viper-yaml/files/configs/config.yaml.tmpl`:

```yaml
app:
  name: {{ .Name }}
  port: 8080

mysql:
  dsn: root:password@tcp(127.0.0.1:3306)/{{ .Name }}?charset=utf8mb4&parseTime=True&loc=Local

redis:
  addr: 127.0.0.1:6379
```

Create `scaffolds/dev-makefile/files/Makefile.tmpl`:

```make
run:
	go run ./cmd/server

test:
	go test ./...
```

Create the remaining template files with compilable MVP code for:

- `cmd/server/main.go`
- `internal/bootstrap/app.go`
- `internal/handler/health.go`
- `internal/router/router.go`
- `internal/config/config.go`
- `pkg/logger/logger.go`
- `pkg/database/mysql.go`
- `pkg/cache/redis.go`
- `Dockerfile`

All templates must be valid Go code after rendering for the selected stack.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/generator -run TestGenerateHTTPProject -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add scaffolds/app-http scaffolds/http-gin scaffolds/config-viper-yaml scaffolds/logger-zerolog scaffolds/db-gorm-mysql scaffolds/cache-redis scaffolds/dev-docker scaffolds/dev-makefile internal/generator/generator_test.go
git commit -m "feat: add modular http scaffold templates"
```

## Task 10: Build the CLI Scaffold Module

**Files:**
- Create: `scaffolds/app-cli/module.yaml`
- Create: `scaffolds/app-cli/files/main.go.tmpl`
- Create: `scaffolds/app-cli/files/cmd/root.go.tmpl`
- Create: `scaffolds/app-cli/files/cmd/version.go.tmpl`
- Test: `go test ./internal/generator -run TestGenerateCLIProject -v`

- [ ] **Step 1: Write the failing test**

Append to `internal/generator/generator_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/generator -run TestGenerateCLIProject -v`
Expected: FAIL because the CLI scaffold module does not exist

- [ ] **Step 3: Write minimal implementation**

Create `scaffolds/app-cli/module.yaml`:

```yaml
name: app-cli
kind: app
requires: []
conflicts: []
files:
  - src: files/main.go.tmpl
    dest: main.go
  - src: files/cmd/root.go.tmpl
    dest: cmd/root.go
  - src: files/cmd/version.go.tmpl
    dest: cmd/version.go
```

Create `scaffolds/app-cli/files/main.go.tmpl`:

```gotemplate
package main

import "{{ .Module }}/cmd"

func main() {
	cmd.Execute()
}
```

Create `scaffolds/app-cli/files/cmd/root.go.tmpl` and `scaffolds/app-cli/files/cmd/version.go.tmpl` with a minimal Cobra CLI.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/generator -run TestGenerateCLIProject -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add scaffolds/app-cli internal/generator/generator_test.go
git commit -m "feat: add cli scaffold module"
```

## Task 11: Wire `buildkit new` to Prompts and Generator

**Files:**
- Modify: `cmd/new.go`
- Modify: `internal/prompts/new_project.go`
- Modify: `internal/generator/render.go`
- Test: `go test ./cmd -run TestNewCommandGeneratesProject -v`

- [ ] **Step 1: Write the failing test**

Append to `cmd/new_test.go`:

```go
func TestNewCommandGeneratesProject(t *testing.T) {
	dir := t.TempDir()
	newCmdFlags = newFlags{
		name:        "demo",
		module:      "demo",
		projectType: "cli",
		output:      dir + "/demo",
		makefile:    true,
	}

	if err := runNewCommand(newCmd); err != nil {
		t.Fatalf("run new command: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./cmd -run TestNewCommandGeneratesProject -v`
Expected: FAIL because the command still returns nil without generating anything

- [ ] **Step 3: Write minimal implementation**

Update `cmd/new.go` to:

```go
func runNewCommand(cmd *cobra.Command) error {
	s, err := buildSpecFromFlags(cmd)
	if err != nil {
		return err
	}
	if !newCmdFlags.defaults && (newCmdFlags.interactive || prompts.NeedsPrompting(s)) {
		s, err = prompts.FillMissing(s)
		if err != nil {
			return err
		}
		spec.ApplyDefaults(&s)
		if err := spec.Validate(s); err != nil {
			return err
		}
	}
	return generator.Generate(s, "scaffolds")
}
```

Set `newCmd.RunE` to call `runNewCommand`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./cmd -run TestNewCommandGeneratesProject -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/new.go cmd/new_test.go internal/prompts/new_project.go internal/generator/render.go
git commit -m "feat: wire buildkit new to prompts and generator"
```

## Task 12: Remove Legacy Generator Code and Update Docs

**Files:**
- Remove: `internal/config/config.go`
- Remove: `internal/prompt/prompt.go`
- Remove: `internal/generator/generator.go`
- Remove: `internal/generator/service.go`
- Remove: `internal/templates/base.go`
- Remove: `internal/templates/server.go`
- Remove: `internal/templates/infra.go`
- Remove: `internal/templates/devops.go`
- Modify: `cmd/add.go`
- Modify: `README.md`
- Test: `go test ./...`

- [ ] **Step 1: Write the failing test**

Add to `cmd/new_test.go`:

```go
func TestLegacyInitCommandIsGone(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"init"})
	if err == nil && cmd != nil && cmd.Name() == "init" {
		t.Fatalf("expected init command to be removed")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./cmd -run TestLegacyInitCommandIsGone -v`
Expected: FAIL if the legacy command surface still exists

- [ ] **Step 3: Write minimal implementation**

Delete the legacy generator/template files listed above.

Reduce `cmd/add.go` to:

```go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Reserved for future scaffold expansion",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("add is not implemented yet")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
```

Update `README.md` examples to use:

```bash
buildkit new
buildkit new --name demo --type http --redis --docker --makefile
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/add.go README.md
git rm internal/config/config.go internal/prompt/prompt.go internal/generator/generator.go internal/generator/service.go internal/templates/base.go internal/templates/server.go internal/templates/infra.go internal/templates/devops.go
git commit -m "refactor: remove legacy inline scaffold generator"
```

## Self-Review

### Spec coverage

- Buildkit naming and repo/module rename: covered by Task 1
- `buildkit new` command shape: covered by Tasks 2, 5, and 11
- interactive plus flag-driven creation: covered by Tasks 4, 5, and 11
- default naming and module behavior: covered by Task 3 and Task 5
- external template files: covered by Tasks 6, 8, 9, and 10
- module manifests and modular resolution: covered by Tasks 6 and 7
- HTTP stack for `gin + viper-yaml + zerolog + gorm-mysql + redis`: covered by Task 9
- lightweight CLI path: covered by Task 10
- cleanup of legacy string templates: covered by Task 12

No spec gaps remain for the MVP described in the approved design.

### Placeholder scan

The only intentionally open-ended item is the requirement in Task 9 that the remaining template files be written as compilable MVP code. That is still specific enough for execution because the exact file list is enumerated and the acceptance condition is explicit: the generated code must compile and the tests must pass. No `TBD` or `TODO` placeholders remain in the plan text.

### Type consistency

- `ProjectSpec`, `HTTPOptions`, `ProjectType`, `ApplyDefaults`, and `Validate` are introduced in Task 3 and reused consistently later.
- `ResolveModuleNames` is introduced in Task 7 and used in Task 8.
- `Generate` is introduced in Task 8 and used in Tasks 9, 10, and 11.
- `runNewCommand` is introduced in Task 11 and matches the command wiring described there.

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-05-26-buildkit-mvp.md`. Two execution options:

**1. Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

Which approach?
