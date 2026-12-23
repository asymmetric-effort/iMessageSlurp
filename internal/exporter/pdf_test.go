package exporter

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

func createTestManifest(t *testing.T) (*forensic.ExportManifest, string) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "chat.db")
	if err := os.WriteFile(dbPath, []byte("test db"), 0644); err != nil {
		t.Fatalf("write test db: %v", err)
	}

	m, err := forensic.NewManifest("1.0.0", "test123", dbPath)
	if err != nil {
		t.Fatalf("NewManifest: %v", err)
	}
	m.Contact = "+15551234567"
	return m, dir
}

func testMessages() []db.ExportMessage {
	text1 := "Hello from contact"
	text2 := "Hello back!"
	text3 := "Check this out"

	return []db.ExportMessage{
		{
			Message: db.Message{
				RowID:    1,
				GUID:     "msg-001",
				Text:     &text1,
				HandleID: 1,
				Service:  "iMessage",
				Date:     700000000000000000,
				IsFromMe: 0,
			},
			SenderIdentifier: "+15551234567",
		},
		{
			Message: db.Message{
				RowID:    2,
				GUID:     "msg-002",
				Text:     &text2,
				HandleID: 1,
				Service:  "iMessage",
				Date:     700000001000000000,
				IsFromMe: 1,
			},
			SenderIdentifier: "Me",
		},
		{
			Message: db.Message{
				RowID:               3,
				GUID:                "msg-003",
				Text:                &text3,
				HandleID:            1,
				Service:             "iMessage",
				Date:                700000002000000000,
				IsFromMe:            0,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "+15551234567",
			Attachments: []db.Attachment{
				{
					RowID:        1,
					GUID:         "att-001",
					Filename:     strPtr("~/Library/Messages/Attachments/photo.jpg"),
					MIMEType:     strPtr("image/jpeg"),
					TransferName: strPtr("photo.jpg"),
					TotalBytes:   102400,
				},
			},
		},
		{
			Message: db.Message{
				RowID:               4,
				GUID:                "msg-004",
				Text:                nil,
				HandleID:            1,
				Service:             "iMessage",
				Date:                700000003000000000,
				IsFromMe:            1,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "Me",
			Attachments: []db.Attachment{
				{
					RowID:        2,
					GUID:         "att-002",
					Filename:     strPtr("~/Library/Messages/Attachments/doc.pdf"),
					MIMEType:     strPtr("application/pdf"),
					TransferName: strPtr("doc.pdf"),
					TotalBytes:   51200,
				},
			},
		},
	}
}

func strPtr(s string) *string {
	return &s
}

func TestGenerate_ProducesPDF(t *testing.T) {
	manifest, dir := createTestManifest(t)
	outputPath := filepath.Join(dir, "export.pdf")

	formatter := NewFormatterWithTZ(time.UTC)
	exporter := NewExporter(formatter, nil, "1.0.0", "test123",
		FontRegular, FontBold, FontMono)

	messages := testMessages()
	err := exporter.Generate(messages, "+15551234567", outputPath, manifest)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	// Verify PDF was created
	fi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("PDF not created: %v", err)
	}
	if fi.Size() == 0 {
		t.Error("PDF file is empty")
	}

	// Verify PDF starts with %PDF header
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read PDF: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Error("file does not start with %PDF header")
	}
}

func TestGenerate_EmptyMessages(t *testing.T) {
	manifest, dir := createTestManifest(t)
	outputPath := filepath.Join(dir, "empty.pdf")

	formatter := NewFormatterWithTZ(time.UTC)
	exporter := NewExporter(formatter, nil, "1.0.0", "test123",
		FontRegular, FontBold, FontMono)

	err := exporter.Generate([]db.ExportMessage{}, "+15551234567", outputPath, manifest)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	fi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("PDF not created: %v", err)
	}
	if fi.Size() == 0 {
		t.Error("PDF file is empty")
	}
}

func TestWriteTo(t *testing.T) {
	manifest, _ := createTestManifest(t)
	formatter := NewFormatterWithTZ(time.UTC)
	exporter := NewExporter(formatter, nil, "1.0.0", "test123",
		FontRegular, FontBold, FontMono)

	var buf bytes.Buffer
	err := exporter.WriteTo(&buf, testMessages(), "+15551234567", manifest)
	if err != nil {
		t.Fatalf("WriteTo() error: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("buffer is empty")
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF")) {
		t.Error("output does not start with %PDF header")
	}
}

func TestIsEmbeddableImage(t *testing.T) {
	tests := []struct {
		mime string
		want bool
	}{
		{"image/jpeg", true},
		{"image/jpg", true},
		{"image/png", true},
		{"image/heic", true},
		{"image/heif", true},
		{"image/gif", true},
		{"application/pdf", false},
		{"", false},
	}

	for _, tt := range tests {
		got := isEmbeddableImage(tt.mime)
		if got != tt.want {
			t.Errorf("isEmbeddableImage(%q) = %v, want %v", tt.mime, got, tt.want)
		}
	}
}

func TestEstimateMessageHeight(t *testing.T) {
	formatter := NewFormatterWithTZ(time.UTC)
	e := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "single line"
	msg := db.ExportMessage{
		Message: db.Message{Text: &text},
	}
	h := e.estimateMessageHeight(msg)
	if h <= 0 {
		t.Errorf("height should be positive, got %f", h)
	}

	multiline := "line1\nline2\nline3"
	msgMulti := db.ExportMessage{
		Message: db.Message{Text: &multiline},
	}
	hMulti := e.estimateMessageHeight(msgMulti)
	if hMulti <= h {
		t.Errorf("multiline height %f should be greater than single line %f", hMulti, h)
	}
}
