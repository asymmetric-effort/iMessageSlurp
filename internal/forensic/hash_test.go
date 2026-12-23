package forensic

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestHashFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	content := []byte("hello world")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	expected := sha256.Sum256(content)
	expectedHex := hex.EncodeToString(expected[:])

	got, err := HashFile(path)
	if err != nil {
		t.Fatalf("HashFile() error: %v", err)
	}
	if got != expectedHex {
		t.Errorf("HashFile() = %q, want %q", got, expectedHex)
	}
}

func TestHashFile_Empty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	expected := sha256.Sum256([]byte{})
	expectedHex := hex.EncodeToString(expected[:])

	got, err := HashFile(path)
	if err != nil {
		t.Fatalf("HashFile() error: %v", err)
	}
	if got != expectedHex {
		t.Errorf("HashFile() = %q, want %q", got, expectedHex)
	}
}

func TestHashFile_NotFound(t *testing.T) {
	_, err := HashFile("/nonexistent/file.txt")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestHashBytes(t *testing.T) {
	data := []byte("test data")
	expected := sha256.Sum256(data)
	expectedHex := hex.EncodeToString(expected[:])

	got := HashBytes(data)
	if got != expectedHex {
		t.Errorf("HashBytes() = %q, want %q", got, expectedHex)
	}
}

func TestHashBytes_Empty(t *testing.T) {
	expected := sha256.Sum256([]byte{})
	expectedHex := hex.EncodeToString(expected[:])

	got := HashBytes([]byte{})
	if got != expectedHex {
		t.Errorf("HashBytes(nil) = %q, want %q", got, expectedHex)
	}
}

func TestHashBytes_Deterministic(t *testing.T) {
	data := []byte("deterministic test")
	hash1 := HashBytes(data)
	hash2 := HashBytes(data)
	if hash1 != hash2 {
		t.Errorf("HashBytes not deterministic: %q != %q", hash1, hash2)
	}
}
