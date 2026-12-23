package cmd

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// createExportTestDB creates a test chat.db with known data for integration testing.
func createExportTestDB(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	defer sqlDB.Close()

	ddl := `
	CREATE TABLE handle (
		ROWID INTEGER PRIMARY KEY AUTOINCREMENT,
		id TEXT NOT NULL,
		country TEXT,
		service TEXT NOT NULL
	);
	CREATE TABLE message (
		ROWID INTEGER PRIMARY KEY AUTOINCREMENT,
		guid TEXT NOT NULL UNIQUE,
		text TEXT,
		handle_id INTEGER DEFAULT 0,
		service TEXT,
		date INTEGER DEFAULT 0,
		date_read INTEGER DEFAULT 0,
		date_delivered INTEGER DEFAULT 0,
		is_from_me INTEGER DEFAULT 0,
		cache_has_attachments INTEGER DEFAULT 0,
		associated_message_guid TEXT,
		attributedBody BLOB
	);
	CREATE TABLE chat (
		ROWID INTEGER PRIMARY KEY AUTOINCREMENT,
		guid TEXT NOT NULL UNIQUE,
		chat_identifier TEXT,
		display_name TEXT
	);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (
		ROWID INTEGER PRIMARY KEY AUTOINCREMENT,
		guid TEXT NOT NULL UNIQUE,
		filename TEXT,
		mime_type TEXT,
		transfer_name TEXT,
		total_bytes INTEGER DEFAULT 0,
		created_date INTEGER DEFAULT 0
	);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	`
	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	dml := `
	INSERT INTO handle (ROWID, id, service) VALUES
		(1, '+15551234567', 'iMessage'),
		(2, '+15559876543', 'SMS');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me) VALUES
		(1, 'g1', 'Hello', 1, 'iMessage', 700000000000000000, 0),
		(2, 'g2', 'Hi back', 1, 'iMessage', 700000001000000000, 1),
		(3, 'g3', 'SMS msg', 2, 'SMS', 700000002000000000, 0);
	`
	if _, err := sqlDB.Exec(dml); err != nil {
		t.Fatalf("insert data: %v", err)
	}

	return dbFilePath
}

func TestRunExport_SingleContact(t *testing.T) {
	testDB := createExportTestDB(t)
	outDir := t.TempDir()
	outFile := filepath.Join(outDir, "export.pdf")

	// Set the global vars
	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	outputPath = outFile
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport() error: %v", err)
	}

	// Verify PDF was created
	fi, err := os.Stat(outFile)
	if err != nil {
		t.Fatalf("PDF not created: %v", err)
	}
	if fi.Size() == 0 {
		t.Error("PDF is empty")
	}
}

func TestRunExport_AllContacts(t *testing.T) {
	testDB := createExportTestDB(t)
	outDir := filepath.Join(t.TempDir(), "exports")

	dbPath = testDB
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport() error: %v", err)
	}

	// Verify output directory was created
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("read output dir: %v", err)
	}

	// Should have 2 PDFs (one per handle with messages)
	pdfCount := 0
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".pdf" {
			pdfCount++
		}
	}
	if pdfCount != 2 {
		t.Errorf("expected 2 PDFs, got %d", pdfCount)
	}
}

func TestRunExport_ContactNotFound(t *testing.T) {
	testDB := createExportTestDB(t)

	dbPath = testDB
	contact = "+10000000000"
	allFlag = false
	outputPath = filepath.Join(t.TempDir(), "out.pdf")
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error for non-existent contact")
	}
}

func TestRunExport_DBNotFound(t *testing.T) {
	dbPath = "/nonexistent/chat.db"
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(t.TempDir(), "out.pdf")
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err == nil {
		t.Fatal("expected error for missing DB")
	}
}

func TestRunExport_AllContacts_Verbose(t *testing.T) {
	testDB := createExportTestDB(t)
	outDir := filepath.Join(t.TempDir(), "exports")

	dbPath = testDB
	contact = ""
	allFlag = true
	outputPath = outDir
	version = "test"
	commitHash = "test123"
	verbose = true
	defer func() { verbose = false }()

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport() error: %v", err)
	}
}

func TestRunExport_CreateOutputDir(t *testing.T) {
	testDB := createExportTestDB(t)
	outDir := filepath.Join(t.TempDir(), "nested", "dir")
	outFile := filepath.Join(outDir, "export.pdf")

	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	outputPath = outFile
	version = "test"
	commitHash = "test123"

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport() error: %v", err)
	}

	if _, err := os.Stat(outFile); err != nil {
		t.Fatalf("PDF not created in nested dir: %v", err)
	}
}
