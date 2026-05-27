package cmd

import "testing"

func TestRootCommandUsesBuildkitName(t *testing.T) {
	if rootCmd.Use != "buildkit" {
		t.Fatalf("expected root command name buildkit, got %q", rootCmd.Use)
	}
}
