package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpen_Success(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open(%q) failed: %v", dbPath, err)
	}
	defer reader.Close()

	if reader.DBFilePath() != dbPath {
		t.Errorf("DBFilePath() = %q, want %q", reader.DBFilePath(), dbPath)
	}
}

func TestOpen_FileNotFound(t *testing.T) {
	_, err := Open("/nonexistent/path/chat.db")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
	if got := err.Error(); !contains(got, "database not found") {
		t.Errorf("error = %q, want it to contain 'database not found'", got)
	}
}

func TestOpen_PermissionDenied(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "chat.db")

	// Create file then remove read permission
	if err := os.WriteFile(dbPath, []byte("test"), 0000); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	_, err := Open(dbPath)
	if err == nil {
		t.Fatal("expected error for permission denied")
	}
}

func TestClose(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	err = reader.Close()
	if err != nil {
		t.Errorf("Close() failed: %v", err)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
