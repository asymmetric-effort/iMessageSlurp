package db

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// createTestDB creates a temporary SQLite database with the iMessage schema
// and test fixture data. Returns the path to the database file.
func createTestDB(t *testing.T) string {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "chat.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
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

	CREATE TABLE chat_message_join (
		chat_id INTEGER,
		message_id INTEGER,
		PRIMARY KEY (chat_id, message_id)
	);

	CREATE TABLE chat_handle_join (
		chat_id INTEGER,
		handle_id INTEGER,
		PRIMARY KEY (chat_id, handle_id)
	);

	CREATE TABLE attachment (
		ROWID INTEGER PRIMARY KEY AUTOINCREMENT,
		guid TEXT NOT NULL UNIQUE,
		filename TEXT,
		mime_type TEXT,
		transfer_name TEXT,
		total_bytes INTEGER DEFAULT 0,
		created_date INTEGER DEFAULT 0
	);

	CREATE TABLE message_attachment_join (
		message_id INTEGER,
		attachment_id INTEGER,
		PRIMARY KEY (message_id, attachment_id)
	);
	`

	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	// Insert test handles
	dml := `
	INSERT INTO handle (ROWID, id, service) VALUES
		(1, '+15551234567', 'iMessage'),
		(2, '+15559876543', 'SMS'),
		(3, 'alice@example.com', 'iMessage');

	-- Insert test messages for handle 1
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, date_read, date_delivered, is_from_me, cache_has_attachments) VALUES
		(1, 'msg-guid-001', 'Hello from contact', 1, 'iMessage', 700000000000000000, 700000001000000000, 0, 0, 0),
		(2, 'msg-guid-002', 'Hello back from me', 1, 'iMessage', 700000002000000000, 0, 700000002000000000, 1, 0),
		(3, 'msg-guid-003', 'Check this photo', 1, 'iMessage', 700000003000000000, 700000004000000000, 0, 0, 1),
		(4, 'msg-guid-004', NULL, 1, 'iMessage', 700000004000000000, 0, 700000004000000000, 1, 1),
		(5, 'msg-guid-005', 'Last message', 1, 'iMessage', 700000005000000000, 700000006000000000, 0, 0, 0);

	-- Insert test messages for handle 2
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me) VALUES
		(6, 'msg-guid-006', 'SMS message', 2, 'SMS', 700000006000000000, 0),
		(7, 'msg-guid-007', 'SMS reply', 2, 'SMS', 700000007000000000, 1);

	-- Handle 3 has no messages

	-- Insert test chats
	INSERT INTO chat (ROWID, guid, chat_identifier, display_name) VALUES
		(1, 'chat-guid-001', '+15551234567', NULL),
		(2, 'chat-guid-002', '+15559876543', 'Bob');

	-- Insert test attachments
	INSERT INTO attachment (ROWID, guid, filename, mime_type, transfer_name, total_bytes, created_date) VALUES
		(1, 'att-guid-001', '~/Library/Messages/Attachments/00/photo.jpg', 'image/jpeg', 'photo.jpg', 102400, 700000003000000000),
		(2, 'att-guid-002', '~/Library/Messages/Attachments/01/doc.pdf', 'application/pdf', 'doc.pdf', 51200, 700000004000000000);

	-- Link attachments to messages
	INSERT INTO message_attachment_join (message_id, attachment_id) VALUES
		(3, 1),
		(4, 2);

	-- Link chats to messages and handles
	INSERT INTO chat_message_join (chat_id, message_id) VALUES
		(1, 1), (1, 2), (1, 3), (1, 4), (1, 5),
		(2, 6), (2, 7);

	INSERT INTO chat_handle_join (chat_id, handle_id) VALUES
		(1, 1),
		(2, 2);
	`

	if _, err := sqlDB.Exec(dml); err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	return dbPath
}
