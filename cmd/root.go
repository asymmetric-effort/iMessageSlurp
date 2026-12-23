package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	dbPath  string
	verbose bool

	version    string
	commitHash string

	// userHomeDir is the function used to resolve the user's home directory.
	// Overridable in tests.
	userHomeDir = os.UserHomeDir
)

var rootCmd = &cobra.Command{
	Use:   "iMessageSlurp",
	Short: "Export iMessage conversations to PDF with forensic integrity",
	Long: `iMessageSlurp connects to the local macOS iMessage database and exports
conversations to PDF files. Exports include all text messages, attachment
metadata, timestamps, and forensic integrity information (SHA256 hashes,
chain-of-custody manifest) suitable for evidentiary use.`,
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		expanded, err := expandPath(dbPath)
		if err != nil {
			return fmt.Errorf("invalid db-path: %w", err)
		}
		dbPath = expanded
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db-path", "~/Library/Messages/chat.db",
		"path to the iMessage chat.db database")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false,
		"enable verbose output")
}

// Execute runs the root command with the given version info.
func Execute(v, c string) error {
	version = v
	commitHash = c
	rootCmd.Version = fmt.Sprintf("v%s (commit %s)", v, c)
	return rootCmd.Execute()
}

// expandPath expands a leading ~ to the user's home directory.
func expandPath(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}
	home, err := userHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, path[1:]), nil
}
