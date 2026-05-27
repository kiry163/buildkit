package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	// Version is overwritten by ldflags at build time
	Version = "0.1.0"
)

var banner = `
 _           _ _     _ _     _       
| |         (_) |   | | |   (_)  _   
| |__  _   _ _| | __| | |  _ _ _| |_ 
|  _ \| | | | | |/ _  | |_/ ) (_   _)
| |_) ) |_| | | ( (_| |  _ (| | | |_ 
|____/|____/|_|\_)____|_| \_)_|  \__) 
`

var rootCmd = &cobra.Command{
	Use:   "buildkit",
	Short: "buildkit - project scaffolder",
	Long: color.HiCyanString(banner) + "\n" +
		color.HiWhiteString("  buildkit scaffolds opinionated project starters.\n") +
		color.HiBlackString("  Built for HTTP services first, with room to grow.\n"),
	Version: Version,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Only print banner if we are not asking for version or help
		// and not in completion mode
		if cmd.Name() != "help" && cmd.Name() != "completion" {
			fmt.Print(color.HiCyanString(banner))
			fmt.Println(color.HiWhiteString("  buildkit scaffolds opinionated project starters.\n"))
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()
}
