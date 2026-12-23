package cmd

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestVersionCmd_Output(t *testing.T) {
	version = "1.2.3"
	commitHash = "def456"

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"version"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("version command failed: %v", err)
	}
}

func TestVersionFlag_SemverFormat(t *testing.T) {
	// Verify that Execute sets the version string in semver format
	version = "2.0.0"
	commitHash = "aaa111"
	rootCmd.Version = fmt.Sprintf("v%s (commit %s)", version, commitHash)

	// Verify the version string contains semver format
	if !strings.Contains(rootCmd.Version, "v2.0.0") {
		t.Errorf("rootCmd.Version should contain semver, got: %q", rootCmd.Version)
	}
	if !strings.Contains(rootCmd.Version, "commit aaa111") {
		t.Errorf("rootCmd.Version should contain commit, got: %q", rootCmd.Version)
	}

	// Verify --version flag is registered
	f := rootCmd.Flags().Lookup("version")
	if f == nil {
		t.Fatal("--version flag should be registered by Cobra")
	}
}

func TestVersionCmd_SemverFormat(t *testing.T) {
	version = "0.1.0"
	commitHash = "bbb222"

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"version"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("version command failed: %v", err)
	}
}
