package attachment

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Tests for error paths in Read() and Info() that need coverage

func TestRead_StatNotFoundError(t *testing.T) {
	fs := newMockFS()
	r := NewReaderWithHome(fs, "/Users/test")

	// File doesn't exist in mockFS — returns os.ErrNotExist from Stat
	_, _, err := r.Read("~/Library/Messages/file.txt", "text/plain")
	var notFound *AttachmentNotFoundError
	if !errors.As(err, &notFound) {
		t.Errorf("expected AttachmentNotFoundError, got %T: %v", err, err)
	}
}

func TestRead_ReadFilePermissionError(t *testing.T) {
	// A file that exists (Stat succeeds) but ReadFile fails with permission error
	fs := &statOkReadDeniedFS{
		path:    "/Users/test/Library/Messages/Attachments/file.txt",
		content: []byte("data"),
	}
	r := NewReaderWithHome(fs, "/Users/test")

	_, _, err := r.Read("~/Library/Messages/Attachments/file.txt", "text/plain")
	var permErr *AttachmentPermissionError
	if !errors.As(err, &permErr) {
		t.Errorf("expected AttachmentPermissionError, got %T: %v", err, err)
	}
}

// statOkReadDeniedFS allows Stat but denies ReadFile
type statOkReadDeniedFS struct {
	path    string
	content []byte
}

func (f *statOkReadDeniedFS) Stat(path string) (os.FileInfo, error) {
	if path != f.path {
		return nil, os.ErrNotExist
	}
	tmp := filepath.Join(os.TempDir(), "statoktest")
	_ = os.WriteFile(tmp, f.content, 0644)
	defer os.Remove(tmp)
	return os.Stat(tmp)
}

func (f *statOkReadDeniedFS) ReadFile(path string) ([]byte, error) {
	if path == f.path {
		return nil, os.ErrPermission
	}
	return nil, os.ErrNotExist
}

func TestInfo_PermissionDenied(t *testing.T) {
	fs := newMockFS()
	absPath := "/Users/test/Library/Messages/Attachments/secret.jpg"
	fs.denyPermission(absPath)

	r := NewReaderWithHome(fs, "/Users/test")
	_, err := r.Info("~/Library/Messages/Attachments/secret.jpg", "image/jpeg")

	var permErr *AttachmentPermissionError
	if !errors.As(err, &permErr) {
		t.Errorf("expected AttachmentPermissionError, got %T: %v", err, err)
	}
}

func TestInfo_GenericError(t *testing.T) {
	// Use a FS that returns a non-standard error
	fs := &genericErrorFS{}
	r := NewReaderWithHome(fs, "/Users/test")

	_, err := r.Info("~/Library/Messages/file.txt", "text/plain")
	if err == nil {
		t.Fatal("expected error")
	}
	// Should not be a typed error
	var notFound *AttachmentNotFoundError
	var permErr *AttachmentPermissionError
	if errors.As(err, &notFound) || errors.As(err, &permErr) {
		t.Error("should be a generic error, not a typed one")
	}
}

type genericErrorFS struct{}

func (genericErrorFS) ReadFile(path string) ([]byte, error) {
	return nil, errors.New("generic FS error")
}

func (genericErrorFS) Stat(path string) (os.FileInfo, error) {
	return nil, errors.New("generic stat error")
}

func TestRead_GenericStatError(t *testing.T) {
	fs := &genericErrorFS{}
	r := NewReaderWithHome(fs, "/Users/test")

	_, _, err := r.Read("~/Library/Messages/file.txt", "text/plain")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRead_GenericReadFileError(t *testing.T) {
	// Stat succeeds but ReadFile returns a generic (non-permission) error
	fs := &statOkReadGenericErrorFS{
		path:    "/Users/test/Library/Messages/Attachments/file.txt",
		content: []byte("data"),
	}
	r := NewReaderWithHome(fs, "/Users/test")

	_, _, err := r.Read("~/Library/Messages/Attachments/file.txt", "text/plain")
	if err == nil {
		t.Fatal("expected error")
	}
	// Should NOT be a typed error
	var notFound *AttachmentNotFoundError
	var permErr *AttachmentPermissionError
	if errors.As(err, &notFound) || errors.As(err, &permErr) {
		t.Error("should be a generic error")
	}
}

type statOkReadGenericErrorFS struct {
	path    string
	content []byte
}

func (f *statOkReadGenericErrorFS) Stat(path string) (os.FileInfo, error) {
	if path != f.path {
		return nil, os.ErrNotExist
	}
	tmp := filepath.Join(os.TempDir(), "gentest")
	_ = os.WriteFile(tmp, f.content, 0644)
	defer os.Remove(tmp)
	return os.Stat(tmp)
}

func (f *statOkReadGenericErrorFS) ReadFile(path string) ([]byte, error) {
	if path == f.path {
		return nil, fmt.Errorf("generic read error")
	}
	return nil, os.ErrNotExist
}

func TestInfo_HashFileError(t *testing.T) {
	// Stat succeeds but HashFile fails (file is unreadable)
	dir := t.TempDir()
	filePath := filepath.Join(dir, "Library", "Messages", "Attachments", "unreadable.jpg")
	os.MkdirAll(filepath.Dir(filePath), 0755)
	os.WriteFile(filePath, []byte("data"), 0000)
	defer os.Chmod(filePath, 0644)

	r := NewReaderWithHome(OSFileSystem{}, dir)
	_, err := r.Info("~/Library/Messages/Attachments/unreadable.jpg", "image/jpeg")
	if err == nil {
		t.Fatal("expected error from HashFile on unreadable file")
	}
}

func TestNewReader_Success(t *testing.T) {
	r, err := NewReader(OSFileSystem{})
	if err != nil {
		t.Fatalf("NewReader() error: %v", err)
	}
	home, _ := os.UserHomeDir()
	if r.homeDir != home {
		t.Errorf("homeDir = %q, want %q", r.homeDir, home)
	}
}
