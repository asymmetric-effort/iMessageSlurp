package forensic

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func createTestFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func TestNewManifest(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("fake database content"))

	m, err := NewManifest("1.0.0", "abc123", dbPath)
	if err != nil {
		t.Fatalf("NewManifest() error: %v", err)
	}

	if m.ToolVersion != "1.0.0" {
		t.Errorf("ToolVersion = %q, want '1.0.0'", m.ToolVersion)
	}
	if m.ToolCommit != "abc123" {
		t.Errorf("ToolCommit = %q, want 'abc123'", m.ToolCommit)
	}
	if m.ExportTime.IsZero() {
		t.Error("ExportTime should not be zero")
	}
	if m.SourceDB.SHA256 == "" {
		t.Error("SourceDB.SHA256 should not be empty")
	}
	if m.SourceDB.Type != "source_db" {
		t.Errorf("SourceDB.Type = %q, want 'source_db'", m.SourceDB.Type)
	}
	if m.SourceDB.SizeBytes != int64(len("fake database content")) {
		t.Errorf("SourceDB.SizeBytes = %d, want %d", m.SourceDB.SizeBytes, len("fake database content"))
	}
}

func TestNewManifest_FileNotFound(t *testing.T) {
	_, err := NewManifest("1.0.0", "abc123", "/nonexistent/chat.db")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestAddAttachment(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("db"))

	m, err := NewManifest("1.0.0", "abc123", dbPath)
	if err != nil {
		t.Fatalf("NewManifest() error: %v", err)
	}

	m.AddAttachment("/path/to/photo.jpg", "sha256hash123", 102400)
	m.AddAttachment("/path/to/doc.pdf", "sha256hash456", 51200)

	if len(m.Attachments) != 2 {
		t.Fatalf("Attachments count = %d, want 2", len(m.Attachments))
	}
	if m.Attachments[0].Path != "/path/to/photo.jpg" {
		t.Errorf("Attachments[0].Path = %q", m.Attachments[0].Path)
	}
	if m.Attachments[0].SHA256 != "sha256hash123" {
		t.Errorf("Attachments[0].SHA256 = %q", m.Attachments[0].SHA256)
	}
	if m.Attachments[1].SizeBytes != 51200 {
		t.Errorf("Attachments[1].SizeBytes = %d", m.Attachments[1].SizeBytes)
	}
}

func TestFinalize(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("db"))
	pdfPath := createTestFile(t, "export.pdf", []byte("fake pdf content"))

	m, err := NewManifest("1.0.0", "abc123", dbPath)
	if err != nil {
		t.Fatalf("NewManifest() error: %v", err)
	}

	if err := m.Finalize(pdfPath); err != nil {
		t.Fatalf("Finalize() error: %v", err)
	}

	if m.ExportPDF.Type != "export_pdf" {
		t.Errorf("ExportPDF.Type = %q, want 'export_pdf'", m.ExportPDF.Type)
	}
	if m.ExportPDF.SHA256 == "" {
		t.Error("ExportPDF.SHA256 should not be empty")
	}
	if m.ExportPDF.SizeBytes != int64(len("fake pdf content")) {
		t.Errorf("ExportPDF.SizeBytes = %d", m.ExportPDF.SizeBytes)
	}
}

func TestFinalize_FileNotFound(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("db"))

	m, err := NewManifest("1.0.0", "abc123", dbPath)
	if err != nil {
		t.Fatalf("NewManifest() error: %v", err)
	}

	err = m.Finalize("/nonexistent/export.pdf")
	if err == nil {
		t.Fatal("expected error for nonexistent PDF")
	}
}

func TestJSON(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("db"))

	m, err := NewManifest("1.0.0", "abc123", dbPath)
	if err != nil {
		t.Fatalf("NewManifest() error: %v", err)
	}

	m.Contact = "+15551234567"
	m.MessageCount = 42
	m.AddAttachment("/path/to/file.jpg", "hash123", 1024)

	data, err := m.JSON()
	if err != nil {
		t.Fatalf("JSON() error: %v", err)
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("JSON output is not valid: %v", err)
	}

	if parsed["tool_version"] != "1.0.0" {
		t.Errorf("tool_version = %v", parsed["tool_version"])
	}
	if parsed["contact"] != "+15551234567" {
		t.Errorf("contact = %v", parsed["contact"])
	}
	if parsed["message_count"].(float64) != 42 {
		t.Errorf("message_count = %v", parsed["message_count"])
	}
}

func TestJSON_RoundTrip(t *testing.T) {
	dbPath := createTestFile(t, "chat.db", []byte("db"))

	original, err := NewManifest("2.0.0", "def456", dbPath)
	if err != nil {
		t.Fatalf("NewManifest() error: %v", err)
	}
	original.Contact = "alice@example.com"
	original.MessageCount = 10

	data, err := original.JSON()
	if err != nil {
		t.Fatalf("JSON() error: %v", err)
	}

	var restored ExportManifest
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("Unmarshal() error: %v", err)
	}

	if restored.ToolVersion != original.ToolVersion {
		t.Errorf("ToolVersion mismatch: %q vs %q", restored.ToolVersion, original.ToolVersion)
	}
	if restored.Contact != original.Contact {
		t.Errorf("Contact mismatch: %q vs %q", restored.Contact, original.Contact)
	}
	if restored.SourceDB.SHA256 != original.SourceDB.SHA256 {
		t.Errorf("SourceDB.SHA256 mismatch")
	}
}
