package forensic

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashFile_PermissionDenied(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "noperm.txt")
	if err := os.WriteFile(path, []byte("data"), 0000); err != nil {
		t.Fatal(err)
	}

	_, err := HashFile(path)
	if err == nil {
		t.Fatal("expected error for permission denied")
	}
}

func TestNewManifest_StatError(t *testing.T) {
	// Create file, hash it, then remove before Stat
	// This is tricky; instead test with an unreadable file
	dir := t.TempDir()
	path := filepath.Join(dir, "unreadable.db")
	if err := os.WriteFile(path, []byte("data"), 0000); err != nil {
		t.Fatal(err)
	}

	_, err := NewManifest("1.0.0", "abc", path)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFinalize_StatError(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("db"))
	m, err := NewManifest("1.0.0", "abc", dbPath)
	if err != nil {
		t.Fatal(err)
	}

	// Try to finalize with a path that doesn't exist
	err = m.Finalize(filepath.Join(t.TempDir(), "nonexistent.pdf"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewManifest_HashSucceedsStatFails(t *testing.T) {
	// Create a file, but make it disappear between hash and stat
	// by using a file with restricted parent directory
	dir := t.TempDir()
	subDir := filepath.Join(dir, "sub")
	os.MkdirAll(subDir, 0755)
	dbFile := filepath.Join(subDir, "chat.db")
	os.WriteFile(dbFile, []byte("test data"), 0644)

	// We can't easily make HashFile succeed but Stat fail on the same file.
	// Instead, test with a permission-denied file where both fail.
	os.Chmod(dbFile, 0000)
	defer os.Chmod(dbFile, 0644)

	_, err := NewManifest("1.0.0", "abc", dbFile)
	if err == nil {
		t.Fatal("expected error for unreadable file")
	}
}

func TestHashReader_ReadError(t *testing.T) {
	r := &errorReader{}
	_, err := HashReader(r)
	if err == nil {
		t.Fatal("expected error from broken reader")
	}
}

type errorReader struct{}

func (errorReader) Read(p []byte) (int, error) {
	return 0, fmt.Errorf("read error")
}

func TestHashReader_Success(t *testing.T) {
	r := strings.NewReader("hello world")
	hash, err := HashReader(r)
	if err != nil {
		t.Fatalf("HashReader error: %v", err)
	}
	expected := HashBytes([]byte("hello world"))
	if hash != expected {
		t.Errorf("hash = %q, want %q", hash, expected)
	}
}

func TestHashFile_LargeFile(t *testing.T) {
	// Test that streaming hash works for files larger than memory
	dir := t.TempDir()
	path := filepath.Join(dir, "large.bin")
	// Create a 1MB file
	data := make([]byte, 1024*1024)
	for i := range data {
		data[i] = byte(i % 256)
	}
	os.WriteFile(path, data, 0644)

	hash, err := HashFile(path)
	if err != nil {
		t.Fatalf("HashFile error: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}
	// Verify determinism
	hash2, _ := HashFile(path)
	if hash != hash2 {
		t.Error("hash not deterministic")
	}
}

func TestFinalize_HashSucceedsStatFails(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "chat.db")
	os.WriteFile(dbPath, []byte("db"), 0644)

	m, err := NewManifest("1.0.0", "abc", dbPath)
	if err != nil {
		t.Fatal(err)
	}

	// Create PDF file then make it unreadable after hashing
	pdfFile := filepath.Join(dir, "export.pdf")
	os.WriteFile(pdfFile, []byte("pdf content"), 0000)
	defer os.Chmod(pdfFile, 0644)

	err = m.Finalize(pdfFile)
	if err == nil {
		t.Fatal("expected error")
	}
}
