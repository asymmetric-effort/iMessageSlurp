package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version and commit hash",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("iMessageSlurp v%s (commit %s)\n", version, commitHash)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
