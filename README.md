# buildkit

`buildkit` is an opinionated project scaffolder for the Go project shapes I use most often.

The first version focuses on HTTP services built with:

- Gin
- Viper with YAML config
- Zerolog
- GORM with MySQL
- optional Redis

It also includes a lightweight Cobra CLI starter.

## Install

```bash
go install github.com/kiry163/buildkit@latest
```

## Usage

Interactive creation:

```bash
buildkit new
```

Flag-driven creation:

```bash
buildkit new --name demo --type http --redis --docker --makefile
```

By default, `buildkit new` runs `go mod tidy` in the generated project after writing files.
Use `--skip-tidy` if you are offline or want to manage dependency resolution yourself:

```bash
buildkit new --name demo --type http --skip-tidy
```

CLI app starter:

```bash
buildkit new --name demo-cli --type cli --makefile
```

If `--name` is omitted, the project defaults to `buildkit-demo`. Generated Go modules default to the project name, not a GitHub path.

## Scaffold Design

Templates are stored as external scaffold modules under `scaffolds/`.

Each module has:

- `module.yaml`
- `files/*.tmpl`

The generator resolves modules from a normalized project spec, then renders the selected templates into the output directory.
Go dependencies are declared by scaffold modules in `module.yaml`, not hardcoded in one shared `go.mod` template.

## Development

```bash
make test
make build
make smoke-test
```
