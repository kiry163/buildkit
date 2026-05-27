package cmd

import (
	"os"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/kiry163/buildkit/internal/generator"
	"github.com/kiry163/buildkit/internal/prompts"
	"github.com/kiry163/buildkit/internal/scaffold"
	"github.com/kiry163/buildkit/internal/spec"
)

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
	skipTidy    bool
}

var newCmdFlags newFlags

var newCmd = newNewCommand()

func newNewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new",
		Short: "Create a new project scaffold",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNewCommand(cmd)
		},
	}

	cmd.Flags().StringVar(&newCmdFlags.name, "name", "", "Project name")
	cmd.Flags().StringVar(&newCmdFlags.module, "module", "", "Go module path")
	cmd.Flags().StringVar(&newCmdFlags.projectType, "type", "", "Project type (http|cli)")
	cmd.Flags().StringVar(&newCmdFlags.output, "output", "", "Output directory")
	cmd.Flags().BoolVar(&newCmdFlags.defaults, "defaults", false, "Use default values")
	cmd.Flags().BoolVar(&newCmdFlags.interactive, "interactive", false, "Force interactive prompts")
	cmd.Flags().StringVar(&newCmdFlags.framework, "framework", "", "HTTP framework")
	cmd.Flags().StringVar(&newCmdFlags.config, "config", "", "Config style")
	cmd.Flags().StringVar(&newCmdFlags.logger, "logger", "", "Logger")
	cmd.Flags().StringVar(&newCmdFlags.db, "db", "", "Database")
	cmd.Flags().BoolVar(&newCmdFlags.redis, "redis", false, "Enable redis")
	cmd.Flags().BoolVar(&newCmdFlags.docker, "docker", false, "Generate Dockerfile")
	cmd.Flags().BoolVar(&newCmdFlags.makefile, "makefile", false, "Generate Makefile")
	cmd.Flags().BoolVar(&newCmdFlags.skipTidy, "skip-tidy", false, "Skip go mod tidy after generation")

	return cmd
}

func buildSpecFromFlags(cmd *cobra.Command) (spec.ProjectSpec, error) {
	flags := cmd.Flags()
	name, _ := flags.GetString("name")
	module, _ := flags.GetString("module")
	projectType, _ := flags.GetString("type")
	output, _ := flags.GetString("output")
	defaults, _ := flags.GetBool("defaults")
	framework, _ := flags.GetString("framework")
	configStyle, _ := flags.GetString("config")
	logger, _ := flags.GetString("logger")
	db, _ := flags.GetString("db")
	redis, _ := flags.GetBool("redis")
	docker, _ := flags.GetBool("docker")
	makefile, _ := flags.GetBool("makefile")

	s := spec.ProjectSpec{
		Name:      name,
		Module:    module,
		Type:      spec.ProjectType(projectType),
		OutputDir: output,
		Defaults:  defaults,
	}

	if s.Type != spec.TypeCLI {
		s.HTTP = &spec.HTTPOptions{
			Framework: framework,
			Config:    configStyle,
			Logger:    logger,
			Database:  db,
			Redis:     redis,
			Docker:    docker,
			Makefile:  makefile,
		}
	}

	spec.ApplyDefaults(&s)

	return s, spec.Validate(s)
}

func runNewCommand(cmd *cobra.Command) error {
	raw, err := rawSpecFromFlags(cmd)
	if err != nil {
		return err
	}

	var s spec.ProjectSpec
	if !raw.Defaults && (flagBool(cmd, "interactive") || !hasChangedFlags(cmd)) {
		s, err = prompts.FillMissing(raw)
		if err != nil {
			return err
		}
	} else {
		s = raw
	}

	spec.ApplyDefaults(&s)
	if err := spec.Validate(s); err != nil {
		return err
	}

	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	scaffoldRoot, err := scaffold.FindRoot(wd)
	if err != nil {
		return err
	}

	return generator.GenerateWithOptions(s, scaffoldRoot, generator.Options{
		Tidy: shouldRunTidy(cmd),
	})
}

func rawSpecFromFlags(cmd *cobra.Command) (spec.ProjectSpec, error) {
	flags := cmd.Flags()
	name, _ := flags.GetString("name")
	module, _ := flags.GetString("module")
	projectType, _ := flags.GetString("type")
	output, _ := flags.GetString("output")
	defaults, _ := flags.GetBool("defaults")
	framework, _ := flags.GetString("framework")
	configStyle, _ := flags.GetString("config")
	logger, _ := flags.GetString("logger")
	db, _ := flags.GetString("db")
	redis, _ := flags.GetBool("redis")
	docker, _ := flags.GetBool("docker")
	makefile, _ := flags.GetBool("makefile")

	s := spec.ProjectSpec{
		Name:      name,
		Module:    module,
		Type:      spec.ProjectType(projectType),
		OutputDir: output,
		Defaults:  defaults,
	}
	if s.Type != spec.TypeCLI {
		s.HTTP = &spec.HTTPOptions{
			Framework: framework,
			Config:    configStyle,
			Logger:    logger,
			Database:  db,
			Redis:     redis,
			Docker:    docker,
			Makefile:  makefile,
		}
	}

	return s, nil
}

func flagBool(cmd *cobra.Command, name string) bool {
	value := cmd.Flag(name).Value.String()
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}

func hasChangedFlags(cmd *cobra.Command) bool {
	changed := false
	cmd.Flags().Visit(func(_ *pflag.Flag) {
		changed = true
	})
	return changed
}

func shouldRunTidy(cmd *cobra.Command) bool {
	return !flagBool(cmd, "skip-tidy")
}

func init() {
	rootCmd.AddCommand(newCmd)
}
