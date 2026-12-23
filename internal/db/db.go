package db

import (
	"database/sql"
	"fmt"
	"os"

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
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &SQLiteReader{
		db:       sqlDB,
		filePath: path,
	}, nil
}

// checkFileAccess verifies the database file is accessible.
func checkFileAccess(path string) error {
	_, err := os.Stat(path)
	if err == nil {
		return nil
	}
	if os.IsNotExist(err) {
		return fmt.Errorf("database not found at %s (you may need to grant Full Disk Access in System Settings > Privacy & Security)", path)
	}
	if os.IsPermission(err) {
		return fmt.Errorf("permission denied for %s (grant Full Disk Access in System Settings > Privacy & Security > Full Disk Access)", path)
	}
	return fmt.Errorf("cannot access database: %w", err)
}

// configurePragmas sets the read-only and journaling pragmas.
func configurePragmas(sqlDB *sql.DB) error {
	for _, pragma := range []string{
		"PRAGMA query_only = ON",
		"PRAGMA journal_mode = OFF",
	} {
		if _, err := sqlDB.Exec(pragma); err != nil {
			return fmt.Errorf("failed to set pragma %q: %w", pragma, err)
		}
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
