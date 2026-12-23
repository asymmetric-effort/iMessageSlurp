package db

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite" // SQLite driver registration
)

// Reader defines all read operations against the iMessage database.
type Reader interface {
	ListHandles() ([]Handle, error)
	GetHandleByID(identifier string) (*Handle, error)
	GetMessagesForHandle(handleRowID int64) ([]ExportMessage, error)
	GetAllChats() ([]Chat, error)
	DBFilePath() string
	Close() error
}

// SQLiteReader is the concrete Reader backed by a real SQLite database.
type SQLiteReader struct {
	db       *sql.DB
	filePath string
}

// sqlOpen is the function used to open a database connection.
// Overridable in tests to simulate failures.
var sqlOpen = sql.Open

// configureDB sets pragmas on a newly opened database connection.
// Overridable in tests to simulate pragma failures.
var configureDB = configurePragmas

// Open opens the iMessage database at the given path in read-only mode.
// Read-only access is critical for forensic integrity.
func Open(path string) (*SQLiteReader, error) {
	if err := checkFileAccess(path); err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf("file:%s?mode=ro", path)
	sqlDB, err := sqlOpen("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := configureDB(sqlDB); err != nil {
		sqlDB.Close()
		return nil, wrapDBError(path, err)
	}

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, wrapDBError(path, err)
	}

	return &SQLiteReader{
		db:       sqlDB,
		filePath: path,
	}, nil
}

// checkFileAccess verifies the database file is actually readable.
// On macOS, os.Stat may succeed on TCC-protected paths even when
// os.Open will be denied, so we must attempt a real open.
func checkFileAccess(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("database not found at %s", path)
		}
		if os.IsPermission(err) {
			return fullDiskAccessError(path)
		}
		return fmt.Errorf("cannot access database: %w", err)
	}
	if fi.IsDir() {
		return fmt.Errorf("%s is a directory, not a database file", path)
	}

	// Attempt a real open — this is the actual TCC check on macOS.
	f, err := os.Open(path)
	if err != nil {
		return fullDiskAccessError(path)
	}
	f.Close()
	return nil
}

// wrapDBError checks for common SQLite access errors and provides
// user-friendly messages, particularly for macOS Full Disk Access issues.
func wrapDBError(path string, err error) error {
	msg := err.Error()
	if strings.Contains(msg, "unable to open database file") ||
		strings.Contains(msg, "not authorized") ||
		strings.Contains(msg, "readonly database") {
		return fullDiskAccessError(path)
	}
	return fmt.Errorf("database error: %w", err)
}

// fullDiskAccessError returns a clear error message directing the user
// to grant Full Disk Access.
func fullDiskAccessError(path string) error {
	return fmt.Errorf(
		"cannot read %s — Full Disk Access required.\n\n"+
			"  1. Open System Settings > Privacy & Security > Full Disk Access\n"+
			"  2. Add your terminal app (Terminal.app, iTerm2, etc.)\n"+
			"  3. If running a standalone binary, also add the iMessageSlurp binary\n"+
			"  4. Restart your terminal and re-run the export",
		path,
	)
}

// configurePragmas sets read-only pragmas for forensic integrity.
// Note: journal_mode is NOT changed because the database may be actively
// open by Messages.app with WAL journaling, and changing it would require
// an exclusive lock (SQLITE_BUSY).
func configurePragmas(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec("PRAGMA query_only = ON"); err != nil {
		return fmt.Errorf("failed to set pragma: %w", err)
	}
	return nil
}

// DBFilePath returns the path to the opened database file.
func (r *SQLiteReader) DBFilePath() string {
	return r.filePath
}

// Close closes the database connection.
func (r *SQLiteReader) Close() error {
	return r.db.Close()
}
