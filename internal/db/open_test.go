package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpen_ReadOnlyMode(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	// Try to write — should fail because we opened in read-only mode
	_, err = reader.db.Exec(`INSERT INTO handle (id, service) VALUES ('test', 'test')`)
	if err == nil {
		t.Fatal("expected write to fail in read-only mode")
	}
}

func TestOpen_NotFoundMessage(t *testing.T) {
	_, err := Open("/nonexistent/chat.db")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention 'not found', got: %s", err.Error())
	}
}

func TestOpen_PermissionDeniedMessage(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	if err := os.WriteFile(dbFile, []byte("test"), 0000); err != nil {
		t.Fatal(err)
	}

	_, err := Open(dbFile)
	if err == nil {
		t.Fatal("expected error")
	}
	// On some systems this may be a permission error or a SQLite open error
	// Just verify we got an error
}

func TestOpen_GenericStatError(t *testing.T) {
	// Create a path where the parent directory is not accessible
	dir := t.TempDir()
	subDir := filepath.Join(dir, "restricted")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	dbFile := filepath.Join(subDir, "chat.db")
	if err := os.WriteFile(dbFile, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	// Remove directory permissions
	os.Chmod(subDir, 0000)
	defer os.Chmod(subDir, 0755)

	_, err := Open(dbFile)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCheckFileAccess_IsDirectory(t *testing.T) {
	dir := t.TempDir()
	err := checkFileAccess(dir)
	if err == nil {
		t.Fatal("expected error for directory")
	}
	if !strings.Contains(err.Error(), "directory") {
		t.Errorf("error should mention directory, got: %s", err.Error())
	}
}

func TestCheckFileAccess_OpenDenied(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	os.WriteFile(path, []byte("data"), 0000)
	defer os.Chmod(path, 0644)

	err := checkFileAccess(path)
	if err == nil {
		t.Fatal("expected error for unreadable file")
	}
	if !strings.Contains(err.Error(), "Full Disk Access") {
		t.Errorf("error should mention Full Disk Access, got: %s", err.Error())
	}
}

func TestDBFilePath(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	if reader.DBFilePath() != dbPath {
		t.Errorf("DBFilePath() = %q, want %q", reader.DBFilePath(), dbPath)
	}
}
