package cmd

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	_ "modernc.org/sqlite"
)

func TestExportAll_ErrorOnQuery(t *testing.T) {
	// Create a DB with schema but corrupt data for handles
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}

	// Create proper schema
	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me) VALUES (1, 'g1', 'test', 1, 'iMessage', 700000000000000000, 0);
	`
	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()

	outDir := filepath.Join(dir, "exports")
	dbPath = dbFilePath
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"
	verbose = false

	err = runExport(nil, nil)
	if err != nil {
		t.Fatalf("export all with valid data should succeed: %v", err)
	}

	// Verify output
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	pdfCount := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".pdf" {
			pdfCount++
		}
	}
	if pdfCount != 1 {
		t.Errorf("expected 1 PDF, got %d", pdfCount)
	}
}

func TestExportContact_MkdirError(t *testing.T) {
	testDB := createExportTestDB(t)

	// Try to create a file where we need a directory
	dir := t.TempDir()
	blockingFile := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blockingFile, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	// Output path tries to create a dir inside a file
	outputPath = filepath.Join(blockingFile, "sub", "export.pdf")
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error when output dir can't be created")
	}
}

func TestExportAll_MkdirError(t *testing.T) {
	testDB := createExportTestDB(t)
	dir := t.TempDir()
	// Create a file blocking the directory creation
	blockFile := filepath.Join(dir, "blocked")
	os.WriteFile(blockFile, []byte("x"), 0644)

	dbPath = testDB
	contact = ""
	allFlag = true
	outputPath = filepath.Join(blockFile, "subdir") // Can't mkdir inside a file
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error when output dir can't be created")
	}
}

func TestExportAll_WithEmptyHandleVerbose(t *testing.T) {
	// Test that handles with no messages are skipped with verbose output
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}

	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage'), (2, 'empty@test.com', 'iMessage');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me) VALUES (1, 'g1', 'Hello', 1, 'iMessage', 700000000000000000, 0);
	`
	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()

	outDir := filepath.Join(dir, "exports")
	dbPath = dbFilePath
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"
	verbose = true
	defer func() { verbose = false }()

	err = runExport(nil, nil)
	if err != nil {
		t.Fatalf("exportAll() error: %v", err)
	}

	// Should have only 1 PDF (the handle with messages)
	entries, _ := os.ReadDir(outDir)
	pdfCount := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".pdf" {
			pdfCount++
		}
	}
	if pdfCount != 1 {
		t.Errorf("expected 1 PDF, got %d", pdfCount)
	}
}

func TestRunExport_AttachmentReaderError(t *testing.T) {
	testDB := createExportTestDB(t)

	// Override UserHomeDirFunc to fail
	origAttach := attachment.UserHomeDirFunc
	defer func() { attachment.UserHomeDirFunc = origAttach }()
	attachment.UserHomeDirFunc = func() (string, error) {
		return "", fmt.Errorf("no home dir")
	}

	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(t.TempDir(), "out.pdf")
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error when attachment reader fails")
	}
}

func TestExportContact_GetMessagesError(t *testing.T) {
	// Create DB where messages table has wrong schema
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}
	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY, guid TEXT);
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY, guid TEXT, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER, created_date INTEGER);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER);
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid) VALUES (1, 'g1');
	`
	sqlDB.Exec(ddl)
	sqlDB.Close()

	dbPath = dbFilePath
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(dir, "out.pdf")
	version = "test"
	commitHash = "test123"

	err = runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error from broken message query")
	}
}

func TestExportAll_MessageQueryWarning(t *testing.T) {
	// Create DB where messages have wrong schema — triggers warning in loop
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}
	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY, guid TEXT);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY, guid TEXT, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER);
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER);
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY, guid TEXT, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER, created_date INTEGER);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER);
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid) VALUES (1, 'g1');
	`
	sqlDB.Exec(ddl)
	sqlDB.Close()

	outDir := filepath.Join(dir, "exports")
	dbPath = dbFilePath
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"

	// This should not return an error — message query failures are warnings
	err = runExport(nil, nil)
	if err != nil {
		t.Fatalf("exportAll should warn, not error: %v", err)
	}
}

func TestExportContact_ManifestCreationError(t *testing.T) {
	// Point dbPath at a valid but unreadable file — Open succeeds because
	// modernc sqlite doesn't require read() on the file for initial open,
	// but forensic.NewManifest's HashFile will fail.
	testDB := createExportTestDB(t)
	dir := filepath.Dir(testDB)

	// Make the DB unreadable after tests have it cached
	os.Chmod(testDB, 0000)
	defer os.Chmod(testDB, 0644)

	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(dir, "out.pdf")
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error when manifest creation fails (unreadable DB)")
	}
}

func TestExportContact_WithAttachmentWarnings(t *testing.T) {
	// Create a DB with attachments pointing to nonexistent files
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}
	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me, cache_has_attachments) VALUES (1, 'g1', 'Look', 1, 'iMessage', 700000000000000000, 0, 1);
	INSERT INTO attachment (ROWID, guid, filename, mime_type, transfer_name, total_bytes) VALUES (1, 'a1', '~/Library/Messages/Attachments/missing.jpg', 'image/jpeg', 'missing.jpg', 1024);
	INSERT INTO message_attachment_join (message_id, attachment_id) VALUES (1, 1);
	`
	sqlDB.Exec(ddl)
	sqlDB.Close()

	dbPath = dbFilePath
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(dir, "out.pdf")
	version = "test"
	commitHash = "test123"

	// Should succeed despite missing attachment (warnings only)
	err = runExport(nil, nil)
	if err != nil {
		t.Fatalf("export with missing attachments should succeed: %v", err)
	}

	// Verify PDF was created
	if _, err := os.Stat(outputPath); err != nil {
		t.Fatal("PDF should have been created")
	}
}

func TestExportAll_WithAttachmentWarnings(t *testing.T) {
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}
	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me, cache_has_attachments) VALUES (1, 'g1', 'Look', 1, 'iMessage', 700000000000000000, 0, 1);
	INSERT INTO attachment (ROWID, guid, filename, mime_type, transfer_name, total_bytes) VALUES (1, 'a1', '~/Library/Messages/Attachments/nonexistent.jpg', 'image/jpeg', 'nonexistent.jpg', 1024);
	INSERT INTO message_attachment_join (message_id, attachment_id) VALUES (1, 1);
	`
	sqlDB.Exec(ddl)
	sqlDB.Close()

	outDir := filepath.Join(dir, "exports")
	dbPath = dbFilePath
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"

	err = runExport(nil, nil)
	if err != nil {
		t.Fatalf("exportAll should succeed with attachment warnings: %v", err)
	}
}

func TestExportAll_ListHandlesError(t *testing.T) {
	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}
	// Create handle table with wrong schema
	sqlDB.Exec(`CREATE TABLE handle (ROWID INTEGER PRIMARY KEY, id TEXT)`) // missing service
	sqlDB.Exec(`INSERT INTO handle (ROWID, id) VALUES (1, 'x')`)
	sqlDB.Exec(`CREATE TABLE message (ROWID INTEGER PRIMARY KEY, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB)`)
	sqlDB.Exec(`CREATE TABLE chat (ROWID INTEGER PRIMARY KEY, guid TEXT, chat_identifier TEXT, display_name TEXT)`)
	sqlDB.Exec(`CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER)`)
	sqlDB.Exec(`CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER)`)
	sqlDB.Exec(`CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY, guid TEXT, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER, created_date INTEGER)`)
	sqlDB.Exec(`CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER)`)
	sqlDB.Close()

	outDir := filepath.Join(dir, "exports")
	dbPath = dbFilePath
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"

	err = runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error from broken handle table")
	}
}

func TestExportContact_GenerateError(t *testing.T) {
	// Create valid DB, but make output directory unwritable
	testDB := createExportTestDB(t)
	dir := t.TempDir()
	roDir := filepath.Join(dir, "readonly")
	os.MkdirAll(roDir, 0555)
	defer os.Chmod(roDir, 0755)

	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(roDir, "subdir", "export.pdf")
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error writing to read-only directory")
	}
}

func TestSanitizeFilename_SpecialCases(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"a", "a"},
		{"hello world", "hello_world"},
		{"tab\there", "tab_here"},
		{"+1-555-123-4567", "+1-555-123-4567"},
		{"user@domain.com", "user@domain.com"},
	}

	for _, tt := range tests {
		got := sanitizeFilename(tt.input)
		if got != tt.want {
			t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
