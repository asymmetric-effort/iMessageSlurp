package cmd

import (
	"fmt"

	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
)

// mockReader implements db.Reader for testing error paths in export functions.
type mockReader struct {
	handles       []db.Handle
	handlesByID   map[string]*db.Handle
	messages      map[int64][]db.ExportMessage
	chats         []db.Chat
	filePath      string
	listErr       error
	getHandleErr  error
	getMessagesErr error
}

func newMockReader(filePath string) *mockReader {
	return &mockReader{
		handlesByID: make(map[string]*db.Handle),
		messages:    make(map[int64][]db.ExportMessage),
		filePath:    filePath,
	}
}

func (m *mockReader) ListHandles() ([]db.Handle, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.handles, nil
}

func (m *mockReader) GetHandleByID(identifier string) (*db.Handle, error) {
	if m.getHandleErr != nil {
		return nil, m.getHandleErr
	}
	h, ok := m.handlesByID[identifier]
	if !ok {
		return nil, fmt.Errorf("no contact found with identifier %q", identifier)
	}
	return h, nil
}

func (m *mockReader) GetMessagesForHandle(handleRowID int64) ([]db.ExportMessage, error) {
	if m.getMessagesErr != nil {
		return nil, m.getMessagesErr
	}
	return m.messages[handleRowID], nil
}

func (m *mockReader) GetAllChats() ([]db.Chat, error) {
	return m.chats, nil
}

func (m *mockReader) DBFilePath() string {
	return m.filePath
}

func (m *mockReader) Close() error {
	return nil
}
