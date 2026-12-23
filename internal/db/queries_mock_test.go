package db

import (
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListHandles_ScanError_Mock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Return 2 columns instead of 3 — Scan into 3 targets will fail
	rows := sqlmock.NewRows([]string{"ROWID", "id"}).AddRow(1, "test")
	mock.ExpectQuery("SELECT ROWID, id, service FROM handle").WillReturnRows(rows)

	reader := &SQLiteReader{db: db, filePath: "/test.db"}
	_, err = reader.ListHandles()
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGetMessagesForHandle_ScanError_Mock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Return fewer columns than expected (11 needed)
	rows := sqlmock.NewRows([]string{"ROWID", "guid"}).AddRow(1, "g1")
	mock.ExpectQuery("SELECT m.ROWID").WillReturnRows(rows)

	reader := &SQLiteReader{db: db, filePath: "/test.db"}
	_, err = reader.GetMessagesForHandle(1)
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGetMessagesForHandle_RowsErr_Mock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Return valid rows but set a rows error
	rows := sqlmock.NewRows([]string{
		"ROWID", "guid", "text", "handle_id", "service",
		"date", "date_read", "date_delivered", "is_from_me",
		"cache_has_attachments", "associated_message_guid",
	}).AddRow(1, "g1", "hi", 1, "iMessage", 700000000000000000, 0, 0, 0, 0, nil).
		RowError(0, fmt.Errorf("row iteration error"))
	mock.ExpectQuery("SELECT m.ROWID").WillReturnRows(rows)

	reader := &SQLiteReader{db: db, filePath: "/test.db"}
	_, err = reader.GetMessagesForHandle(1)
	if err == nil {
		t.Fatal("expected rows.Err() error")
	}
}

func TestGetAllChats_ScanError_Mock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Return fewer columns than the 4 expected
	rows := sqlmock.NewRows([]string{"ROWID", "guid"}).AddRow(1, "g1")
	mock.ExpectQuery("SELECT ROWID, guid, chat_identifier, display_name FROM chat").WillReturnRows(rows)

	reader := &SQLiteReader{db: db, filePath: "/test.db"}
	_, err = reader.GetAllChats()
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGetAttachmentsForMessage_ScanError_Mock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Return fewer columns than the 7 expected
	rows := sqlmock.NewRows([]string{"ROWID", "guid"}).AddRow(1, "a1")
	mock.ExpectQuery("SELECT a.ROWID").WillReturnRows(rows)

	reader := &SQLiteReader{db: db, filePath: "/test.db"}
	_, err = reader.getAttachmentsForMessage(1)
	if err == nil {
		t.Fatal("expected scan error")
	}
}
