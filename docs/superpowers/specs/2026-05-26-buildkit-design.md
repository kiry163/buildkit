# Buildkit Design

## Overview

`buildkit` is a personal-use, semi-general scaffolding CLI for creating project skeletons through either interactive prompts or direct flags.

This project is not intended to be a fully generic scaffolding platform. The first release should focus on the author's common stack and workflows:

- HTTP services as the primary template type
- CLI tools as a lightweight secondary template type
- future frontend support, especially Vue, as an extension path rather than a first-release goal

The core design goal is to avoid hardcoded source-file templates embedded as large Go strings. Instead, template assets should live outside the generator code and be assembled from composable modules.

## Naming

- Product name: `buildkit`
- Repository name: `buildkit`
- Go module for this project: `github.com/kiry163/buildkit`
- CLI binary name: `buildkit`

Generated projects must not default their Go module path to `github.com/kiry163/<name>`. The generated module should default to the project name itself unless the user explicitly provides a module path.

## Product Scope

### First-release goals

- interactive CLI scaffolding
- flag-driven non-interactive scaffolding
- HTTP service template path
- lightweight CLI app template path
- modular scaffold composition
- external template files and manifests

### Explicit non-goals for the first release

- frontend template generation
- plugin marketplace or third-party plugin runtime
- highly dynamic project patching for arbitrary existing repositories
- broad framework and infrastructure matrix support

## CLI Design

The CLI should use `cobra`.

### Primary commands

- `buildkit new`
- `buildkit add`

`buildkit new` is the primary first-release command. `buildkit add` is reserved for follow-up scaffold expansion, but does not need to be feature-complete in the first implementation.

### Creation modes

`buildkit new` must support:

- interactive mode
- flag-driven mode

Behavior rules:

- if required information is missing, the command should enter interactive prompting to complete the missing fields
- if the supplied flags are complete enough, the command should generate the project directly
- `--defaults` should generate a recommended project shape without requiring step-by-step prompts

### Default values

If `--name` is not provided:

- project name defaults to `buildkit-demo`
- output directory defaults to `buildkit-demo`
- Go module defaults to `buildkit-demo`

If `--name` is provided:

- project name is the provided value
- output directory defaults to the provided value
- Go module defaults to the provided value

The generated project module path should only become a full remote path when the user explicitly provides one.

## First-release Template Types

### HTTP service

This is the main template path and should be implemented first.

Default stack:

- HTTP framework: `gin`
- configuration: `viper` with YAML config files
- logger: `zerolog`
- database: `gorm` with `mysql`
- cache: optional `redis`

The first version may expose a small set of flags that currently only support one concrete implementation. That is acceptable if the CLI contract is designed to allow future expansion without changing the overall command model.

### CLI app

This is the secondary template path and should remain intentionally lightweight in the first release.

Suggested minimum shape:

- `cobra`
- `main.go`
- `cmd/root.go`
- `cmd/version.go`
- basic `Makefile`

## Project Structure for Generated HTTP Services

The generated HTTP project should follow a structure between simple layered architecture and heavy DDD. It should keep the common layers obvious without introducing too much ceremony.

```text
<project>/
├── cmd/
│   └── server/
│       └── main.go
├── configs/
│   └── config.yaml
├── internal/
│   ├── bootstrap/
│   │   └── app.go
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   └── health.go
│   ├── model/
│   ├── repository/
│   ├── router/
│   │   └── router.go
│   └── service/
├── pkg/
│   ├── cache/
│   │   └── redis.go
│   ├── database/
│   │   └── mysql.go
│   └── logger/
│       └── logger.go
├── .gitignore
├── Dockerfile
├── Makefile
└── go.mod
```

Layer responsibilities:

- `internal/handler`: HTTP input handling
- `internal/service`: business logic
- `internal/repository`: persistence-facing access logic
- `internal/model`: models and shared business structures
- `internal/router`: route registration
- `internal/bootstrap`: dependency wiring and application startup assembly
- `pkg/logger`, `pkg/database`, `pkg/cache`: reusable infrastructure wrappers

## Internal Architecture of Buildkit

The generator itself should be divided into focused packages.

```text
buildkit/
├── cmd/
├── internal/
│   ├── generator/
│   ├── manifest/
│   ├── prompts/
│   ├── scaffold/
│   └── spec/
├── scaffolds/
└── main.go
```

### Responsibilities

- `cmd/`: cobra command definitions, flag parsing, command dispatch
- `internal/spec/`: normalized project description model used by the whole program
- `internal/prompts/`: interactive question flow that fills or completes the spec
- `internal/generator/`: resolves modules, renders templates, writes output
- `internal/manifest/`: manifest parsing and validation
- `internal/scaffold/`: scaffold discovery, module resolution, dependency ordering
- `scaffolds/`: file-based template modules and manifests

## Spec Model

All user input, whether from prompts or flags, should normalize into a single spec structure before generation starts.

Suggested top-level shape:

```go
type ProjectSpec struct {
    Name      string
    Module    string
    Type      ProjectType
    OutputDir string
    Defaults  bool

    HTTP *HTTPOptions
    CLI  *CLIOptions

    Features FeatureOptions
}
```

Suggested HTTP options:

```go
type HTTPOptions struct {
    Framework string
    Config    string
    Logger    string
    Database  string
    Redis     bool
    Docker    bool
    Makefile  bool
}
```

The exact field set can evolve, but the design requirement is stable: prompt answers and flags must both feed the same normalized model.

## Scaffold Module Design

Buildkit should use a composable module system instead of one giant template tree or hardcoded inline strings.

Suggested module set for the first release:

- `base`
- `app-http`
- `app-cli`
- `http-gin`
- `config-viper-yaml`
- `logger-zerolog`
- `db-gorm-mysql`
- `cache-redis`
- `dev-docker`
- `dev-makefile`

### Resolution rules

Example resolution for an HTTP project:

- `type=http` => `base + app-http`
- `framework=gin` => `http-gin`
- `config=viper-yaml` => `config-viper-yaml`
- `logger=zerolog` => `logger-zerolog`
- `db=gorm-mysql` => `db-gorm-mysql`
- `redis=true` => `cache-redis`
- `docker=true` => `dev-docker`
- `makefile=true` => `dev-makefile`

The generator should not spread this logic across template rendering branches. It should resolve a module set first, then render those modules in dependency order.

## Scaffold Filesystem Layout

Each scaffold module should live in its own directory and include a manifest plus template files.

Example:

```text
scaffolds/http-gin/
├── module.yaml
└── files/
    ├── internal/router/router.go.tmpl
    └── internal/server/http.go.tmpl
```

Suggested `module.yaml` shape:

```yaml
name: http-gin
kind: feature
requires:
  - app-http
conflicts: []
files:
  - src: files/internal/router/router.go.tmpl
    dest: internal/router/router.go
  - src: files/internal/server/http.go.tmpl
    dest: internal/server/http.go
```

The precise schema can change, but manifests should support:

- module identity
- dependencies
- conflicts
- file mappings
- optional priority or order hints if needed

## Template Engine Strategy

The first release should use Go's `text/template`.

The design change from the reference project is not the template language. The important change is:

- template files live outside Go code
- templates are grouped by module
- conditional behavior should mostly happen through module selection rather than many conditionals inside a single template

This means Buildkit should prefer:

- selecting `cache-redis` only when Redis is enabled

instead of:

- rendering a shared template with many `if .Redis` branches

Small template conditions are still acceptable where they simplify output, but coarse feature composition should happen at module resolution time.

## Generation Flow

The generator flow should be:

1. collect flags
2. establish defaults
3. prompt for missing required values when needed
4. normalize into `ProjectSpec`
5. validate the spec
6. resolve scaffold modules
7. validate module dependencies and conflicts
8. render templates into the target directory
9. run selected post-generation steps if any are part of first-release scope

Post-generation steps should remain conservative in the first implementation. Auto-running many toolchain commands is not required for the design to succeed.

## `buildkit new` Prompt Flow

Suggested prompt sequence:

1. project name
2. Go module
3. project type: `http` or `cli`
4. if `http`:
   - framework: `gin`
   - config: `viper-yaml`
   - logger: `zerolog`
   - database: `gorm-mysql`
   - enable Redis
   - generate Dockerfile
   - generate Makefile

This flow intentionally stays small and optimized for the author's real usage rather than breadth.

## Flag Surface for First Release

Suggested minimum flags for `buildkit new`:

- `--name`
- `--module`
- `--type`
- `--output`
- `--defaults`
- `--interactive`
- `--framework`
- `--config`
- `--logger`
- `--db`
- `--redis`
- `--docker`
- `--makefile`

Some flags may only support one implementation at first. That is acceptable if validation errors are explicit and the naming leaves room for future options.

## Extensibility Plan

Frontend support should not be implemented in the first release, but the architecture should keep room for it.

The most important design choices for future frontend support are:

- `type` remains an extensible project classification
- scaffold modules remain capability-based rather than tied only to backend services
- module resolution does not assume all outputs are Go server projects

That future path could naturally introduce modules such as:

- `app-frontend`
- `frontend-vue-vite`
- `frontend-router`
- `frontend-pinia`

without redesigning the generator core.

## Tradeoff Summary

### Chosen approach

External file-based templates plus composable scaffold modules and manifests.

### Why this approach

- more maintainable than large inline string templates
- better separation between generation logic and template assets
- enough flexibility for HTTP, CLI, and future Vue support
- avoids overbuilding a full plugin platform in the first release

### Rejected alternatives

- one large template tree with broad inline branching:
  simpler initially, but weak for modular growth
- a fully declarative plugin platform:
  stronger long-term extensibility, but too heavy for the first release

## Implementation Guidance

The first implementation should optimize for a stable end-to-end path, not for breadth.

Recommended implementation order:

1. command skeleton with `buildkit new`
2. normalized spec model
3. prompt flow
4. scaffold manifest loader
5. module resolution
6. file rendering
7. first HTTP template path
8. lightweight CLI template path
9. optional `buildkit add` support

## Final Design Decision

Buildkit will be a Cobra-based CLI scaffolder that supports both interactive and flag-driven creation, uses a normalized project spec, resolves composable scaffold modules from external manifest-backed template directories, and first focuses on generating HTTP services based on the stack:

- `gin`
- `viper` with YAML
- `zerolog`
- `gorm` with `mysql`
- optional `redis`

while preserving a clean extension path for CLI templates and later Vue frontend support.
