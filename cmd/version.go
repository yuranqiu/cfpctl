package cmd

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		label := version
		if info, ok := debug.ReadBuildInfo(); ok && label == "dev" && info.Main.Version != "" && info.Main.Version != "(devel)" {
			label = info.Main.Version
		}
		fmt.Printf("cfpctl %s\n", label)
		fmt.Printf("commit: %s\n", commit)
		fmt.Printf("built:  %s\n", date)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
