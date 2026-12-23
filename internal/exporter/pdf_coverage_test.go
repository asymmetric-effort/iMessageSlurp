package exporter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

// mockAttachmentFS provides controllable file system responses.
type mockAttachmentFS struct {
	files map[string][]byte
}

func (m *mockAttachmentFS) ReadFile(path string) ([]byte, error) {
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}

func (m *mockAttachmentFS) Stat(path string) (os.FileInfo, error) {
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	// Write to temp to get real FileInfo
	tmp := filepath.Join(os.TempDir(), "pdftest")
	_ = os.WriteFile(tmp, data, 0644)
	defer os.Remove(tmp)
	return os.Stat(tmp)
}

func TestGenerate_WithAttachments(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	if err := os.WriteFile(dbFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	manifest, err := forensic.NewManifest("1.0.0", "test", dbFile)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Contact = "+15551234567"

	// Create a minimal valid JPEG (just enough to not crash image.Decode)
	// This is not a real image but tests the error path gracefully
	mockFS := &mockAttachmentFS{
		files: map[string][]byte{
			"/home/testuser/Library/Messages/Attachments/photo.jpg": []byte("not a real jpeg"),
		},
	}
	attachReader := attachment.NewReaderWithHome(mockFS, "/home/testuser")

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, attachReader, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "See attached"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:               1,
				GUID:                "msg-att-001",
				Text:                &text,
				Date:                700000000000000000,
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
				RowID:               2,
				GUID:                "msg-att-002",
				Text:                nil,
				Date:                700000001000000000,
				IsFromMe:            1,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "Me",
			Attachments: []db.Attachment{
				{
					RowID:        2,
					GUID:         "att-002",
					Filename:     strPtr("~/Library/Messages/Attachments/missing.heic"),
					MIMEType:     strPtr("image/heic"),
					TransferName: strPtr("photo.heic"),
					TotalBytes:   204800,
				},
			},
		},
		// Attachment with no filename
		{
			Message: db.Message{
				RowID:               3,
				GUID:                "msg-att-003",
				Text:                strPtr("another"),
				Date:                700000002000000000,
				IsFromMe:            0,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "+15551234567",
			Attachments: []db.Attachment{
				{
					RowID:        3,
					GUID:         "att-003",
					Filename:     nil,
					MIMEType:     nil,
					TransferName: nil,
					TotalBytes:   0,
				},
			},
		},
	}

	outputPath := filepath.Join(dir, "export.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	fi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() == 0 {
		t.Error("PDF is empty")
	}
}

func TestGenerate_LongConversation(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	if err := os.WriteFile(dbFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	manifest, err := forensic.NewManifest("1.0.0", "test", dbFile)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Contact = "+15551234567"

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Generate 100 messages to test page breaks
	var messages []db.ExportMessage
	for i := 0; i < 100; i++ {
		text := strings.Repeat("This is a test message with some content. ", 3)
		isFromMe := 0
		sender := "+15551234567"
		if i%3 == 0 {
			isFromMe = 1
			sender = "Me"
		}
		messages = append(messages, db.ExportMessage{
			Message: db.Message{
				RowID:    int64(i + 1),
				GUID:     "guid-" + strings.Repeat("0", 3) + string(rune('0'+i%10)),
				Text:     &text,
				Date:     700000000000000000 + int64(i)*1000000000,
				IsFromMe: isFromMe,
			},
			SenderIdentifier: sender,
		})
	}

	outputPath := filepath.Join(dir, "long.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	fi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() < 10000 {
		t.Errorf("long PDF seems too small: %d bytes", fi.Size())
	}
}

func TestGenerate_MultilineMessages(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	if err := os.WriteFile(dbFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	manifest, err := forensic.NewManifest("1.0.0", "test", dbFile)
	if err != nil {
		t.Fatal(err)
	}

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "Line 1\nLine 2\nLine 3\nLine 4\nLine 5"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:    1,
				GUID:     "multiline-001",
				Text:     &text,
				Date:     700000000000000000,
				IsFromMe: 0,
			},
			SenderIdentifier: "+15551234567",
		},
	}

	outputPath := filepath.Join(dir, "multi.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestGenerate_EmptyLineMessages(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Message with empty lines — SplitTextWithWordWrap returns empty for ""
	text := "\n\n\n"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID: 1, GUID: "empty-lines", Text: &text,
				Date: 700000000000000000, IsFromMe: 0,
			},
			SenderIdentifier: "+15551234567",
		},
	}

	outputPath := filepath.Join(dir, "empty_lines.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestGenerate_SingleCharMessages(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Very short messages that may cause SplitTextWithWordWrap to return empty
	text := ""
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID: 1, GUID: "empty-text", Text: &text,
				Date: 700000000000000000, IsFromMe: 0,
			},
			SenderIdentifier: "+15551234567",
		},
	}

	outputPath := filepath.Join(dir, "single_char.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestMinFloat(t *testing.T) {
	tests := []struct {
		vals []float64
		want float64
	}{
		{[]float64{1.0, 2.0, 3.0}, 1.0},
		{[]float64{3.0, 1.0, 2.0}, 1.0},
		{[]float64{5.0}, 5.0},
		{[]float64{0.5, 0.3, 1.0}, 0.3},
	}

	for _, tt := range tests {
		got := minFloat(tt.vals...)
		if got != tt.want {
			t.Errorf("minFloat(%v) = %f, want %f", tt.vals, got, tt.want)
		}
	}
}

func TestGenerate_InvalidFont(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	if err := os.WriteFile(dbFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	manifest, err := forensic.NewManifest("1.0.0", "test", dbFile)
	if err != nil {
		t.Fatal(err)
	}

	formatter := NewFormatterWithTZ(time.UTC)
	// Use invalid font data
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		[]byte("bad font"), FontBold, FontMono)

	err = exp.Generate([]db.ExportMessage{}, "+15551234567", filepath.Join(dir, "out.pdf"), manifest)
	if err == nil {
		t.Fatal("expected error for invalid font")
	}
}

func TestEstimateMessageHeight_WithAttachments(t *testing.T) {
	formatter := NewFormatterWithTZ(time.UTC)
	e := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "text"
	msg := db.ExportMessage{
		Message: db.Message{Text: &text},
		Attachments: []db.Attachment{
			{GUID: "a1"}, {GUID: "a2"},
		},
	}
	h := e.estimateMessageHeight(msg)
	if h <= lineHeight*3 {
		t.Errorf("expected height > %f with attachments, got %f", lineHeight*3, h)
	}
}

func TestEstimateMessageHeight_NilText(t *testing.T) {
	formatter := NewFormatterWithTZ(time.UTC)
	e := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	msg := db.ExportMessage{
		Message: db.Message{Text: nil},
	}
	h := e.estimateMessageHeight(msg)
	if h <= 0 {
		t.Errorf("expected positive height, got %f", h)
	}
}
