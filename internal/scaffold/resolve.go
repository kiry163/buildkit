package scaffold

import (
	"fmt"

	"github.com/kiry163/buildkit/internal/spec"
)

func ResolveModuleNames(s spec.ProjectSpec) ([]string, error) {
	switch s.Type {
	case spec.TypeHTTP:
		names := []string{"base", "app-http", "http-gin", "config-viper-yaml", "logger-zerolog", "db-gorm-mysql"}
		if s.HTTP != nil && s.HTTP.Redis {
			names = append(names, "cache-redis")
		}
		if s.HTTP != nil && s.HTTP.Docker {
			names = append(names, "dev-docker")
		}
		if s.HTTP != nil && s.HTTP.Makefile {
			names = append(names, "dev-makefile")
		}
		return names, nil
	case spec.TypeCLI:
		return []string{"base", "app-cli", "dev-makefile"}, nil
	default:
		return nil, fmt.Errorf("unsupported project type %q", s.Type)
	}
}
