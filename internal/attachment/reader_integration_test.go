package attachment

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

func TestOSFileSystem_ReadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	content := []byte("hello world")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	fs := OSFileSystem{}
	data, err := fs.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if string(data) != string(content) {
		t.Errorf("data = %q, want %q", data, content)
	}
}

func TestOSFileSystem_ReadFile_NotFound(t *testing.T) {
	fs := OSFileSystem{}
	_, err := fs.ReadFile("/nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestOSFileSystem_Stat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	fs := OSFileSystem{}
	fi, err := fs.Stat(path)
	if err != nil {
		t.Fatalf("Stat error: %v", err)
	}
	if fi.Size() != 4 {
		t.Errorf("size = %d, want 4", fi.Size())
	}
}

func TestOSFileSystem_Stat_NotFound(t *testing.T) {
	fs := OSFileSystem{}
	_, err := fs.Stat("/nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestInfo_Success(t *testing.T) {
	dir := t.TempDir()
	content := []byte("test file content")
	filePath := filepath.Join(dir, "Library", "Messages", "Attachments", "photo.jpg")
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatal(err)
	}

	r := NewReaderWithHome(OSFileSystem{}, dir)
	info, err := r.Info("~/Library/Messages/Attachments/photo.jpg", "image/jpeg")
	if err != nil {
		t.Fatalf("Info() error: %v", err)
	}

	if !info.Exists {
		t.Error("Exists should be true")
	}
	if info.SizeBytes != int64(len(content)) {
		t.Errorf("SizeBytes = %d, want %d", info.SizeBytes, len(content))
	}
	expectedHash := forensic.HashBytes(content)
	if info.SHA256 != expectedHash {
		t.Errorf("SHA256 = %q, want %q", info.SHA256, expectedHash)
	}
}

func TestInfo_NotFound(t *testing.T) {
	r := NewReaderWithHome(OSFileSystem{}, "/tmp/nonexistent_home")
	_, err := r.Info("~/Library/Messages/Attachments/missing.jpg", "image/jpeg")
	if err == nil {
		t.Fatal("expected error")
	}
	var notFound *AttachmentNotFoundError
	if !isAttachmentNotFoundError(err, &notFound) {
		t.Errorf("expected AttachmentNotFoundError, got %T", err)
	}
}

func isAttachmentNotFoundError(err error, target **AttachmentNotFoundError) bool {
	e, ok := err.(*AttachmentNotFoundError)
	if ok {
		*target = e
	}
	return ok
}

func TestRead_RealFS(t *testing.T) {
	dir := t.TempDir()
	content := []byte("image bytes")
	filePath := filepath.Join(dir, "Library", "Messages", "Attachments", "img.png")
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatal(err)
	}

	r := NewReaderWithHome(OSFileSystem{}, dir)
	data, info, err := r.Read("~/Library/Messages/Attachments/img.png", "image/png")
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if string(data) != string(content) {
		t.Errorf("data mismatch")
	}
	if !info.Exists {
		t.Error("should exist")
	}
	if info.MIMEType != "image/png" {
		t.Errorf("MIMEType = %q", info.MIMEType)
	}
}

func TestResolve_NoTilde(t *testing.T) {
	r := NewReaderWithHome(newMockFS(), "/Users/test")
	got := r.Resolve("/absolute/path")
	if got != "/absolute/path" {
		t.Errorf("Resolve('/absolute/path') = %q", got)
	}
}
