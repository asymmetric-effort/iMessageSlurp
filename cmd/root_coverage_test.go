package cmd

import (
	"testing"
)

func TestExpandPath_AllCases(t *testing.T) {
	// Test that the function handles edge cases
	tests := []struct {
		name  string
		input string
	}{
		{"empty string", ""},
		{"just slash", "/"},
		{"windows-like", "C:\\Users\\test"},
		{"dot path", "./relative"},
		{"double dot", "../parent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := expandPath(tt.input)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			// All non-tilde paths should be returned unchanged
			if result != tt.input {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, result, tt.input)
			}
		})
	}
}

func TestExecute_HelpDoesNotError(t *testing.T) {
	rootCmd.SetArgs([]string{"--help"})
	err := Execute("1.0.0", "abc123")
	if err != nil {
		t.Errorf("help should not error: %v", err)
	}
}

func TestExecute_ExportHelp(t *testing.T) {
	rootCmd.SetArgs([]string{"export", "--help"})
	err := Execute("1.0.0", "abc123")
	if err != nil {
		t.Errorf("export help should not error: %v", err)
	}
}
