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
