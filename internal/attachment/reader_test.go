package attachment

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

// mockFS is a test double for FileSystem.
type mockFS struct {
	files map[string][]byte
	perms map[string]bool // false = permission denied on ReadFile
}

func newMockFS() *mockFS {
	return &mockFS{
		files: make(map[string][]byte),
		perms: make(map[string]bool),
	}
}

func (m *mockFS) addFile(path string, content []byte) {
	m.files[path] = content
	m.perms[path] = true
}

func (m *mockFS) denyPermission(path string) {
	m.files[path] = []byte{}
	m.perms[path] = false
}

func (m *mockFS) ReadFile(path string) ([]byte, error) {
	if perm, ok := m.perms[path]; ok && !perm {
		return nil, os.ErrPermission
	}
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}

func (m *mockFS) Stat(path string) (os.FileInfo, error) {
	if perm, ok := m.perms[path]; ok && !perm {
		return nil, os.ErrPermission
	}
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	// Use a real temp file to get a valid FileInfo
	tmpDir := os.TempDir()
	tmpPath := filepath.Join(tmpDir, "mockstat")
	_ = os.WriteFile(tmpPath, data, 0644)
	defer os.Remove(tmpPath)
	return os.Stat(tmpPath)
}

func TestResolve_TildeExpansion(t *testing.T) {
	r := NewReaderWithHome(newMockFS(), "/Users/testuser")

	tests := []struct {
		input string
		want  string
	}{
		{"~/Library/Messages/Attachments/photo.jpg", "/Users/testuser/Library/Messages/Attachments/photo.jpg"},
		{"/absolute/path/file.txt", "/absolute/path/file.txt"},
		{"relative/path.txt", "relative/path.txt"},
	}

	for _, tt := range tests {
		got := r.Resolve(tt.input)
		if got != tt.want {
			t.Errorf("Resolve(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestRead_Success(t *testing.T) {
	fs := newMockFS()
	content := []byte("image data here")
	absPath := "/Users/testuser/Library/Messages/Attachments/photo.jpg"
	fs.addFile(absPath, content)

	r := NewReaderWithHome(fs, "/Users/testuser")

	data, info, err := r.Read("~/Library/Messages/Attachments/photo.jpg", "image/jpeg")
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}

	if string(data) != string(content) {
		t.Errorf("data = %q, want %q", data, content)
	}
	if !info.Exists {
		t.Error("info.Exists should be true")
	}
	if info.MIMEType != "image/jpeg" {
		t.Errorf("info.MIMEType = %q, want 'image/jpeg'", info.MIMEType)
	}

	expectedHash := forensic.HashBytes(content)
	if info.SHA256 != expectedHash {
		t.Errorf("info.SHA256 = %q, want %q", info.SHA256, expectedHash)
	}
}

func TestRead_NotFound(t *testing.T) {
	fs := newMockFS()
	r := NewReaderWithHome(fs, "/Users/testuser")

	_, info, err := r.Read("~/Library/Messages/Attachments/missing.jpg", "image/jpeg")

	var notFound *AttachmentNotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected AttachmentNotFoundError, got %T: %v", err, err)
	}
	if info.Exists {
		t.Error("info.Exists should be false")
	}
}

func TestRead_PermissionDenied(t *testing.T) {
	fs := newMockFS()
	absPath := "/Users/testuser/Library/Messages/Attachments/secret.jpg"
	fs.denyPermission(absPath)

	r := NewReaderWithHome(fs, "/Users/testuser")

	_, _, err := r.Read("~/Library/Messages/Attachments/secret.jpg", "image/jpeg")

	var permErr *AttachmentPermissionError
	if !errors.As(err, &permErr) {
		t.Fatalf("expected AttachmentPermissionError, got %T: %v", err, err)
	}
}

func TestAttachmentNotFoundError_Message(t *testing.T) {
	err := &AttachmentNotFoundError{Path: "/path/to/file"}
	want := "attachment not found: /path/to/file"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestAttachmentPermissionError_Message(t *testing.T) {
	err := &AttachmentPermissionError{Path: "/path/to/file"}
	want := "permission denied for attachment: /path/to/file"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestNewReader(t *testing.T) {
	r, err := NewReader(OSFileSystem{})
	if err != nil {
		t.Fatalf("NewReader() error: %v", err)
	}
	if r.homeDir == "" {
		t.Error("homeDir should not be empty")
	}
}

func TestNewReader_HomeDirError(t *testing.T) {
	orig := UserHomeDirFunc
	defer func() { UserHomeDirFunc = orig }()
	UserHomeDirFunc = func() (string, error) {
		return "", fmt.Errorf("no home directory")
	}

	_, err := NewReader(OSFileSystem{})
	if err == nil {
		t.Fatal("expected error when UserHomeDir fails")
	}
}
