package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExpandPath_UserHomeDirError(t *testing.T) {
	orig := userHomeDir
	defer func() { userHomeDir = orig }()
	userHomeDir = func() (string, error) {
		return "", fmt.Errorf("no home dir")
	}

	_, err := expandPath("~/something")
	if err == nil {
		t.Fatal("expected error when UserHomeDir fails")
	}
	if !strings.Contains(err.Error(), "cannot determine home directory") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPersistentPreRunE_ExpandPathError(t *testing.T) {
	orig := userHomeDir
	defer func() { userHomeDir = orig }()
	userHomeDir = func() (string, error) {
		return "", fmt.Errorf("no home dir")
	}

	dbPath = "~/Library/Messages/chat.db"
	err := rootCmd.PersistentPreRunE(nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid db-path") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExpandPath_Tilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("cannot get home dir: %v", err)
	}

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "tilde prefix",
			input: "~/Library/Messages/chat.db",
			want:  filepath.Join(home, "Library/Messages/chat.db"),
		},
		{
			name:  "absolute path unchanged",
			input: "/tmp/test.db",
			want:  "/tmp/test.db",
		},
		{
			name:  "relative path unchanged",
			input: "relative/path.db",
			want:  "relative/path.db",
		},
		{
			name:  "tilde only",
			input: "~",
			want:  home,
		},
		{
			name:  "tilde with slash",
			input: "~/",
			want:  home,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := expandPath(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("expandPath(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExecute_Version(t *testing.T) {
	// Reset args to simulate CLI invocation
	rootCmd.SetArgs([]string{"version"})
	err := Execute("1.0.0", "abc123")
	if err != nil {
		t.Errorf("Execute version command failed: %v", err)
	}
}
