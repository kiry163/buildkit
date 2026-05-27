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
