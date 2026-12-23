package db

import (
	"testing"
)

func TestListHandles(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	handles, err := reader.ListHandles()
	if err != nil {
		t.Fatalf("ListHandles() failed: %v", err)
	}
	if len(handles) != 3 {
		t.Fatalf("ListHandles() returned %d handles, want 3", len(handles))
	}

	// Sorted by id: alice@example.com, +15551234567, +15559876543
	expected := []struct {
		id      string
		service string
	}{
		{"+15551234567", "iMessage"},
		{"+15559876543", "SMS"},
		{"alice@example.com", "iMessage"},
	}
	for i, exp := range expected {
		if handles[i].ID != exp.id {
			t.Errorf("handles[%d].ID = %q, want %q", i, handles[i].ID, exp.id)
		}
		if handles[i].Service != exp.service {
			t.Errorf("handles[%d].Service = %q, want %q", i, handles[i].Service, exp.service)
		}
	}
}

func TestGetHandleByID_Found(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	h, err := reader.GetHandleByID("+15551234567")
	if err != nil {
		t.Fatalf("GetHandleByID failed: %v", err)
	}
	if h.RowID != 1 {
		t.Errorf("RowID = %d, want 1", h.RowID)
	}
	if h.Service != "iMessage" {
		t.Errorf("Service = %q, want 'iMessage'", h.Service)
	}
}

func TestGetHandleByID_NotFound(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	_, err = reader.GetHandleByID("+10000000000")
	if err == nil {
		t.Fatal("expected error for non-existent handle")
	}
}

func TestGetMessagesForHandle(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	messages, err := reader.GetMessagesForHandle(1)
	if err != nil {
		t.Fatalf("GetMessagesForHandle(1) failed: %v", err)
	}
	if len(messages) != 5 {
		t.Fatalf("got %d messages, want 5", len(messages))
	}

	// First message: from contact
	if messages[0].GUID != "msg-guid-001" {
		t.Errorf("messages[0].GUID = %q, want 'msg-guid-001'", messages[0].GUID)
	}
	if messages[0].SenderIdentifier != "+15551234567" {
		t.Errorf("messages[0].SenderIdentifier = %q, want '+15551234567'", messages[0].SenderIdentifier)
	}
	if messages[0].Text == nil || *messages[0].Text != "Hello from contact" {
		t.Errorf("messages[0].Text = %v, want 'Hello from contact'", messages[0].Text)
	}

	// Second message: from me
	if messages[1].SenderIdentifier != "Me" {
		t.Errorf("messages[1].SenderIdentifier = %q, want 'Me'", messages[1].SenderIdentifier)
	}

	// Third message: has 1 attachment
	if len(messages[2].Attachments) != 1 {
		t.Fatalf("messages[2] has %d attachments, want 1", len(messages[2].Attachments))
	}
	if messages[2].Attachments[0].GUID != "att-guid-001" {
		t.Errorf("attachment GUID = %q, want 'att-guid-001'", messages[2].Attachments[0].GUID)
	}
	if messages[2].Attachments[0].TotalBytes != 102400 {
		t.Errorf("attachment size = %d, want 102400", messages[2].Attachments[0].TotalBytes)
	}

	// Fourth message: null text, has attachment
	if messages[3].Text != nil {
		t.Errorf("messages[3].Text should be nil, got %q", *messages[3].Text)
	}
	if len(messages[3].Attachments) != 1 {
		t.Fatalf("messages[3] has %d attachments, want 1", len(messages[3].Attachments))
	}
}

func TestGetMessagesForHandle_NoMessages(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	// Handle 3 (alice@example.com) has no messages
	messages, err := reader.GetMessagesForHandle(3)
	if err != nil {
		t.Fatalf("GetMessagesForHandle(3) failed: %v", err)
	}
	if len(messages) != 0 {
		t.Errorf("got %d messages, want 0", len(messages))
	}
}

func TestGetMessagesForHandle_SMSContact(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	messages, err := reader.GetMessagesForHandle(2)
	if err != nil {
		t.Fatalf("GetMessagesForHandle(2) failed: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	if messages[0].Service != "SMS" {
		t.Errorf("messages[0].Service = %q, want 'SMS'", messages[0].Service)
	}
}

func TestGetAllChats(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	chats, err := reader.GetAllChats()
	if err != nil {
		t.Fatalf("GetAllChats() failed: %v", err)
	}
	if len(chats) != 2 {
		t.Fatalf("got %d chats, want 2", len(chats))
	}
	if chats[0].ChatIdentifier != "+15551234567" {
		t.Errorf("chats[0].ChatIdentifier = %q, want '+15551234567'", chats[0].ChatIdentifier)
	}
	if chats[1].DisplayName == nil || *chats[1].DisplayName != "Bob" {
		t.Errorf("chats[1].DisplayName = %v, want 'Bob'", chats[1].DisplayName)
	}
}

func TestGetMessagesForHandle_OrderedByDate(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer reader.Close()

	messages, err := reader.GetMessagesForHandle(1)
	if err != nil {
		t.Fatalf("GetMessagesForHandle(1) failed: %v", err)
	}

	for i := 1; i < len(messages); i++ {
		if messages[i].Date < messages[i-1].Date {
			t.Errorf("messages not ordered by date: messages[%d].Date=%d < messages[%d].Date=%d",
				i, messages[i].Date, i-1, messages[i-1].Date)
		}
	}
}
