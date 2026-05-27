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
	if s.Type == spec.TypeHTTP {
		if s.HTTP == nil {
			return true
		}
		return s.HTTP.Framework == "" || s.HTTP.Config == "" || s.HTTP.Logger == "" || s.HTTP.Database == ""
	}
	return false
}

func FillMissing(s spec.ProjectSpec) (spec.ProjectSpec, error) {
	if s.Name == "" {
		if err := survey.AskOne(&survey.Input{
			Message: "Project name:",
			Default: "buildkit-demo",
		}, &s.Name, survey.WithValidator(survey.Required)); err != nil {
			return s, fmt.Errorf("ask project name: %w", err)
		}
	}

	if s.Module == "" {
		if err := survey.AskOne(&survey.Input{
			Message: "Go module:",
			Default: s.Name,
		}, &s.Module, survey.WithValidator(survey.Required)); err != nil {
			return s, fmt.Errorf("ask module: %w", err)
		}
	}

	if s.Type == "" {
		projectType := string(spec.TypeHTTP)
		if err := survey.AskOne(&survey.Select{
			Message: "Project type:",
			Options: []string{string(spec.TypeHTTP), string(spec.TypeCLI)},
			Default: projectType,
		}, &projectType); err != nil {
			return s, fmt.Errorf("ask project type: %w", err)
		}
		s.Type = spec.ProjectType(projectType)
	}

	if s.OutputDir == "" {
		s.OutputDir = s.Name
	}

	if s.Type == spec.TypeHTTP {
		if s.HTTP == nil {
			s.HTTP = &spec.HTTPOptions{}
		}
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

	return s, nil
}
