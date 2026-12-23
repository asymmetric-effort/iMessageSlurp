package attachment

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

// FileSystem abstracts file system operations for testability.
type FileSystem interface {
	ReadFile(path string) ([]byte, error)
	Stat(path string) (os.FileInfo, error)
}

// OSFileSystem is the real file system implementation.
type OSFileSystem struct{}

func (OSFileSystem) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (OSFileSystem) Stat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// AttachmentInfo holds metadata about an attachment file.
type AttachmentInfo struct {
	AbsolutePath string
	SizeBytes    int64
	SHA256       string
	MIMEType     string
	Exists       bool
}

// UserHomeDirFunc is the function used to resolve the user's home directory.
// Overridable in tests.
var UserHomeDirFunc = os.UserHomeDir

// Reader reads and catalogs attachment files.
type Reader struct {
	fs      FileSystem
	homeDir string
}

// NewReader creates a new attachment reader.
func NewReader(fs FileSystem) (*Reader, error) {
	home, err := UserHomeDirFunc()
	if err != nil {
		return nil, err
	}
	return &Reader{fs: fs, homeDir: home}, nil
}

// NewReaderWithHome creates a reader with an explicit home directory (for testing).
func NewReaderWithHome(fs FileSystem, homeDir string) *Reader {
	return &Reader{fs: fs, homeDir: homeDir}
}

// Resolve expands the attachment filename from the database to an absolute path.
// iMessage stores paths with a literal "~" prefix.
func (r *Reader) Resolve(dbFilename string) string {
	if strings.HasPrefix(dbFilename, "~") {
		return filepath.Join(r.homeDir, dbFilename[1:])
	}
	return dbFilename
}

// Read returns the attachment bytes and metadata.
// Returns AttachmentNotFoundError if the file does not exist.
// Returns AttachmentPermissionError if the file cannot be read due to permissions.
func (r *Reader) Read(dbFilename string, mimeType string) ([]byte, AttachmentInfo, error) {
	absPath := r.Resolve(dbFilename)

	fi, err := r.fs.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, AttachmentInfo{AbsolutePath: absPath, Exists: false}, &AttachmentNotFoundError{Path: absPath}
		}
		if os.IsPermission(err) {
			return nil, AttachmentInfo{AbsolutePath: absPath, Exists: false}, &AttachmentPermissionError{Path: absPath}
		}
		return nil, AttachmentInfo{}, err
	}

	data, err := r.fs.ReadFile(absPath)
	if err != nil {
		if os.IsPermission(err) {
			return nil, AttachmentInfo{AbsolutePath: absPath, Exists: true}, &AttachmentPermissionError{Path: absPath}
		}
		return nil, AttachmentInfo{}, err
	}

	info := AttachmentInfo{
		AbsolutePath: absPath,
		SizeBytes:    fi.Size(),
		SHA256:       forensic.HashBytes(data),
		MIMEType:     mimeType,
		Exists:       true,
	}

	return data, info, nil
}

// Info returns metadata about an attachment without reading its full contents.
// Uses streaming hash for large files.
func (r *Reader) Info(dbFilename string, mimeType string) (AttachmentInfo, error) {
	absPath := r.Resolve(dbFilename)

	fi, err := r.fs.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return AttachmentInfo{AbsolutePath: absPath, Exists: false}, &AttachmentNotFoundError{Path: absPath}
		}
		if os.IsPermission(err) {
			return AttachmentInfo{AbsolutePath: absPath, Exists: false}, &AttachmentPermissionError{Path: absPath}
		}
		return AttachmentInfo{}, err
	}

	hash, err := forensic.HashFile(absPath)
	if err != nil {
		return AttachmentInfo{}, err
	}

	return AttachmentInfo{
		AbsolutePath: absPath,
		SizeBytes:    fi.Size(),
		SHA256:       hash,
		MIMEType:     mimeType,
		Exists:       true,
	}, nil
}
