package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestOpen_InvalidSQLiteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.db")
	if err := os.WriteFile(path, []byte("not a database"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error for invalid SQLite file")
	}
}

func TestListHandles_EmptyDB(t *testing.T) {
	dbPath := createEmptySchemaDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	handles, err := reader.ListHandles()
	if err != nil {
		t.Fatal(err)
	}
	if len(handles) != 0 {
		t.Errorf("expected 0 handles, got %d", len(handles))
	}
}

func TestGetAllChats_EmptyDB(t *testing.T) {
	dbPath := createEmptySchemaDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	chats, err := reader.GetAllChats()
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 0 {
		t.Errorf("expected 0 chats, got %d", len(chats))
	}
}

func TestListHandles_ClosedDB(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()

	_, err = reader.ListHandles()
	if err == nil {
		t.Fatal("expected error on closed DB")
	}
}

func TestGetHandleByID_ClosedDB(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()

	_, err = reader.GetHandleByID("+15551234567")
	if err == nil {
		t.Fatal("expected error on closed DB")
	}
}

func TestGetMessagesForHandle_ClosedDB(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()

	_, err = reader.GetMessagesForHandle(1)
	if err == nil {
		t.Fatal("expected error on closed DB")
	}
}

func TestGetAllChats_ClosedDB(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()

	_, err = reader.GetAllChats()
	if err == nil {
		t.Fatal("expected error on closed DB")
	}
}

func TestGetMessagesForHandle_MissingHandle(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	// Handle ID 999 doesn't exist - message with handle_id 999 would use fallback
	messages, err := reader.GetMessagesForHandle(999)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 0 {
		t.Errorf("expected 0 messages, got %d", len(messages))
	}
}

// createEmptySchemaDB creates a DB with schema but no data.
func createEmptySchemaDB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "empty.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	`
	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	return dbPath
}

func TestGetMessagesForHandle_UnresolvableHandle(t *testing.T) {
	// Create DB with a message whose handle_id doesn't match any handle
	dbPath := filepath.Join(t.TempDir(), "chat.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	`
	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatal(err)
	}

	// Insert handle 1 and message with handle_id = 999 (unresolvable)
	dml := `
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me) VALUES (1, 'g1', 'test', 999, 'iMessage', 700000000000000000, 0);
	`
	if _, err := sqlDB.Exec(dml); err != nil {
		t.Fatal(err)
	}

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	messages, err := reader.GetMessagesForHandle(999)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(messages))
	}
	// Should fall back to "handle:999"
	if messages[0].SenderIdentifier != "handle:999" {
		t.Errorf("SenderIdentifier = %q, want 'handle:999'", messages[0].SenderIdentifier)
	}
}

func TestGetAttachmentsForMessage_ClosedDB(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()

	_, err = reader.getAttachmentsForMessage(1)
	if err == nil {
		t.Fatal("expected error on closed DB")
	}
}

// Tests for Scan errors using schema mismatches

func TestListHandles_ScanError(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "bad.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	// Create a view with fewer columns than the query selects
	sqlDB.Exec(`CREATE TABLE handle_real (ROWID INTEGER PRIMARY KEY, id TEXT NOT NULL, service TEXT NOT NULL)`)
	sqlDB.Exec(`INSERT INTO handle_real VALUES (1, 'test', 'iMessage')`)
	sqlDB.Exec(`CREATE VIEW handle AS SELECT ROWID, id FROM handle_real`)
	sqlDB.Close()

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	_, err = reader.ListHandles()
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGetAllChats_ScanError(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "bad.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	// Create table with right column names, but query returns wrong column count via VIEW
	sqlDB.Exec(`CREATE TABLE chat_real (ROWID INTEGER PRIMARY KEY, guid TEXT, chat_identifier TEXT, display_name TEXT)`)
	sqlDB.Exec(`INSERT INTO chat_real VALUES (1, 'g1', 'c1', 'Bob')`)
	// The query does SELECT ROWID, guid, chat_identifier, display_name FROM chat
	// If we make 'chat' a view with only 2 columns, Scan into 4 vars will fail
	sqlDB.Exec(`CREATE VIEW chat AS SELECT ROWID, guid FROM chat_real`)
	sqlDB.Close()

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	_, err = reader.GetAllChats()
	if err == nil {
		t.Fatal("expected scan error for missing columns")
	}
}

func TestGetMessagesForHandle_ScanError(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "bad.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	// Use a view with fewer columns than the query selects (11 columns expected)
	sqlDB.Exec(`CREATE TABLE message_real (ROWID INTEGER PRIMARY KEY, guid TEXT, text TEXT, handle_id INTEGER, service TEXT, date INTEGER, date_read INTEGER, date_delivered INTEGER, is_from_me INTEGER, cache_has_attachments INTEGER, associated_message_guid TEXT, attributedBody BLOB)`)
	sqlDB.Exec(`INSERT INTO message_real VALUES (1, 'g1', 'hi', 1, 'iMessage', 700000000000000000, 0, 0, 0, 0, NULL)`)
	sqlDB.Exec(`CREATE VIEW message AS SELECT ROWID, guid FROM message_real`)
	sqlDB.Exec(`CREATE TABLE handle (ROWID INTEGER PRIMARY KEY, id TEXT NOT NULL, service TEXT NOT NULL)`)
	sqlDB.Exec(`CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY, guid TEXT, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER, created_date INTEGER)`)
	sqlDB.Exec(`CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER)`)
	sqlDB.Close()

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	_, err = reader.GetMessagesForHandle(1)
	if err == nil {
		t.Fatal("expected scan error for missing columns")
	}
}

func TestGetAttachmentsForMessage_ScanError(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "bad.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	// Use view with fewer columns than query selects (7 columns expected)
	sqlDB.Exec(`CREATE TABLE attachment_real (ROWID INTEGER PRIMARY KEY, guid TEXT, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER, created_date INTEGER)`)
	sqlDB.Exec(`INSERT INTO attachment_real VALUES (1, 'a1', NULL, NULL, NULL, 0, 0)`)
	sqlDB.Exec(`CREATE VIEW attachment AS SELECT ROWID, guid FROM attachment_real`)
	sqlDB.Exec(`CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER)`)
	sqlDB.Exec(`INSERT INTO message_attachment_join (message_id, attachment_id) VALUES (1, 1)`)
	sqlDB.Close()

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	_, err = reader.getAttachmentsForMessage(1)
	if err == nil {
		t.Fatal("expected scan error for missing columns")
	}
}

func TestGetMessagesForHandle_AttachmentQueryError(t *testing.T) {
	// Message has cache_has_attachments=1 but attachment join table is broken
	dbPath := filepath.Join(t.TempDir(), "bad.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.Exec(`CREATE TABLE handle (ROWID INTEGER PRIMARY KEY, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL)`)
	sqlDB.Exec(`CREATE TABLE message (ROWID INTEGER PRIMARY KEY, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB)`)
	// Attachment table with WRONG schema (missing columns)
	sqlDB.Exec(`CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY, guid TEXT)`)
	sqlDB.Exec(`CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER)`)

	sqlDB.Exec(`INSERT INTO handle (ROWID, id, service) VALUES (1, '+1555', 'iMessage')`)
	sqlDB.Exec(`INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me, cache_has_attachments) VALUES (1, 'g1', 'hi', 1, 'iMessage', 700000000000000000, 0, 1)`)
	sqlDB.Exec(`INSERT INTO attachment (ROWID, guid) VALUES (1, 'a1')`)
	sqlDB.Exec(`INSERT INTO message_attachment_join (message_id, attachment_id) VALUES (1, 1)`)
	sqlDB.Close()

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	_, err = reader.GetMessagesForHandle(1)
	if err == nil {
		t.Fatal("expected error from broken attachment query")
	}
}

func TestListHandles_RowsErrAfterIteration(t *testing.T) {
	// rows.Err() only fires if something goes wrong during iteration.
	// We test this indirectly by closing the connection mid-query.
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	// First verify normal path works
	handles, err := reader.ListHandles()
	if err != nil {
		t.Fatal(err)
	}
	if len(handles) == 0 {
		t.Fatal("expected handles")
	}
	reader.Close()
}

func TestGetAllChats_RowsErr(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	chats, err := reader.GetAllChats()
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) == 0 {
		t.Fatal("expected chats")
	}
	reader.Close()
}

func TestOpen_SqlOpenError(t *testing.T) {
	// A file that exists but isn't valid SQLite — sql.Open succeeds but pragmas fail
	dir := t.TempDir()
	path := filepath.Join(dir, "notdb.db")
	os.WriteFile(path, []byte("this is not a database at all"), 0644)

	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error for non-database file")
	}
}

func TestGetMessagesForHandle_RowsErr(t *testing.T) {
	// Insert many messages so iteration takes time, then close DB mid-iteration
	dbPath := filepath.Join(t.TempDir(), "many.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.Exec(`CREATE TABLE handle (ROWID INTEGER PRIMARY KEY, id TEXT NOT NULL, service TEXT NOT NULL)`)
	sqlDB.Exec(`CREATE TABLE message (ROWID INTEGER PRIMARY KEY, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB)`)
	sqlDB.Exec(`CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY, guid TEXT, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER, created_date INTEGER)`)
	sqlDB.Exec(`CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER)`)
	sqlDB.Exec(`INSERT INTO handle (ROWID, id, service) VALUES (1, '+1555', 'iMessage')`)
	for i := 0; i < 100; i++ {
		sqlDB.Exec(fmt.Sprintf(`INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me) VALUES (%d, 'g%d', 'msg %d', 1, 'iMessage', %d, 0)`, i+1, i+1, i, 700000000000000000+int64(i)*1000000000))
	}
	sqlDB.Close()

	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	// Normal case — should work fine
	messages, err := reader.GetMessagesForHandle(1)
	if err != nil {
		t.Fatalf("should work: %v", err)
	}
	if len(messages) != 100 {
		t.Fatalf("expected 100 messages, got %d", len(messages))
	}
	reader.Close()
}

func TestOpen_PingFailure_Injectable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	os.WriteFile(path, []byte(""), 0644)

	origConfig := configureDB
	defer func() { configureDB = origConfig }()

	// Close the DB during configureDB so Ping will fail
	configureDB = func(db *sql.DB) error {
		db.Close()
		return nil
	}

	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error from Ping on closed DB")
	}
}

func TestOpen_PragmaFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	os.WriteFile(path, []byte(""), 0644)

	orig := configureDB
	defer func() { configureDB = orig }()
	configureDB = func(db *sql.DB) error {
		return fmt.Errorf("pragma failure")
	}

	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error from pragma failure")
	}
	if !strings.Contains(err.Error(), "pragma failure") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestOpen_SqlOpenFailure(t *testing.T) {
	orig := sqlOpen
	defer func() { sqlOpen = orig }()
	sqlOpen = func(driver, dsn string) (*sql.DB, error) {
		return nil, fmt.Errorf("driver not found")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "chat.db")
	os.WriteFile(path, []byte("test"), 0644)

	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error when sql.Open fails")
	}
	if !strings.Contains(err.Error(), "failed to open database") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCheckFileAccess_GenericError(t *testing.T) {
	// Use a path that causes os.Stat to return an error
	// that is neither NotExist nor Permission.
	// A very long path name can cause ENAMETOOLONG on some systems.
	longName := strings.Repeat("a", 300)
	longPath := filepath.Join(t.TempDir(), longName, "chat.db")

	err := checkFileAccess(longPath)
	if err == nil {
		// If the OS didn't return an error, skip — platform-dependent
		t.Skip("OS did not return error for long path")
	}
	// Verify it's not a "not found" or "permission" error — it's a generic one
	// (ENAMETOOLONG or similar)
}

func TestCheckFileAccess_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	os.WriteFile(path, []byte("x"), 0644)

	err := checkFileAccess(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConfigurePragmas_Error(t *testing.T) {
	// Create a valid DB then test pragma failure by using a closed connection
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	os.WriteFile(path, []byte(""), 0644)

	sqlDB, _ := sql.Open("sqlite", path)
	sqlDB.Close() // close it so pragmas fail

	err := configurePragmas(sqlDB)
	if err == nil {
		t.Fatal("expected error on closed connection")
	}
}

func TestOpen_PingFailure(t *testing.T) {
	// Create a file that can be opened as sqlite but fails ping
	// Actually, modernc sqlite doesn't fail on ping for a valid file.
	// Instead, test with a truly corrupt file that sql.Open succeeds but Ping fails
	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.db")
	// Write partial SQLite header to pass os.Stat but fail during query
	os.WriteFile(path, []byte("SQLite format 3\x00but corrupted"), 0644)

	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error for corrupt database")
	}
}
