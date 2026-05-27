package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func TestNewCommandRegistered(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"new"})
	if err != nil {
		t.Fatalf("find new command: %v", err)
	}
	if cmd == nil || cmd.Name() != "new" {
		t.Fatalf("expected new command to be registered")
	}
}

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

func TestNewCommandGeneratesProject(t *testing.T) {
	dir := t.TempDir()
	cmd := newTestNewCommand()
	_ = cmd.Flags().Set("name", "demo")
	_ = cmd.Flags().Set("module", "demo")
	_ = cmd.Flags().Set("type", "cli")
	_ = cmd.Flags().Set("output", filepath.Join(dir, "demo"))
	_ = cmd.Flags().Set("makefile", "true")
	_ = cmd.Flags().Set("skip-tidy", "true")

	if err := runNewCommand(cmd); err != nil {
		t.Fatalf("run new command: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "demo", "go.mod")); err != nil {
		t.Fatalf("expected generated go.mod: %v", err)
	}
}

func newTestNewCommand() *cobra.Command {
	return newNewCommand()
}

func TestShouldRunTidyDefaultsToTrue(t *testing.T) {
	cmd := newTestNewCommand()
	if !shouldRunTidy(cmd) {
		t.Fatalf("expected tidy to run by default")
	}
}

func TestShouldRunTidyHonorsSkipTidy(t *testing.T) {
	cmd := newTestNewCommand()
	_ = cmd.Flags().Set("skip-tidy", "true")

	if shouldRunTidy(cmd) {
		t.Fatalf("expected tidy to be skipped")
	}
}
