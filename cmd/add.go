package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Reserved for future scaffold expansion",
	RunE: func(_ *cobra.Command, _ []string) error {
		return fmt.Errorf("add is not implemented yet")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
