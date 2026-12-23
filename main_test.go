package main

import (
	"testing"
)

func TestMainPackage(t *testing.T) {
	// Verify the package-level variables exist and have defaults
	if Version != "dev" {
		t.Errorf("Version = %q, want 'dev'", Version)
	}
	if CommitHash != "unknown" {
		t.Errorf("CommitHash = %q, want 'unknown'", CommitHash)
	}
}
