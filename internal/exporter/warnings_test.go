package exporter

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

func TestAttachmentWarnings_MissingFile(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)

	// Mock FS with no files — all attachments will be missing
	mockFS := &embedMockFS{files: map[string][]byte{}}
	attachReader := attachment.NewReaderWithHome(mockFS, "/home/testuser")

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, attachReader, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "file attached"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:               1,
				GUID:                "warn-001",
				Text:                &text,
				Date:                700000000000000000,
				IsFromMe:            0,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "+15551234567",
			Attachments: []db.Attachment{
				{
					RowID:        1,
					GUID:         "att-warn",
					Filename:     strPtr("~/Library/Messages/Attachments/missing.jpg"),
					MIMEType:     strPtr("image/jpeg"),
					TransferName: strPtr("missing.jpg"),
					TotalBytes:   1024,
				},
			},
		},
	}

	outputPath := filepath.Join(dir, "warn.pdf")
	exp.ResetWarnings()
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	warnings := exp.AttachmentWarnings()
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(warnings))
	}

	// Verify manifest also has warnings
	if len(manifest.AttachmentWarnings) != 1 {
		t.Errorf("manifest should have 1 warning, got %d", len(manifest.AttachmentWarnings))
	}
}

func TestResetWarnings(t *testing.T) {
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	exp.attachWarnings = []string{"warning1", "warning2"}
	if len(exp.AttachmentWarnings()) != 2 {
		t.Fatal("expected 2 warnings")
	}

	exp.ResetWarnings()
	if len(exp.AttachmentWarnings()) != 0 {
		t.Error("expected 0 warnings after reset")
	}
}

func TestSanitizeAttachmentName(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Attachment with control characters in name
	text := "see file"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:               1,
				GUID:                "sanitize-001",
				Text:                &text,
				Date:                700000000000000000,
				IsFromMe:            0,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "+15551234567",
			Attachments: []db.Attachment{
				{
					RowID:        1,
					GUID:         "att-sanitize",
					Filename:     nil,
					MIMEType:     strPtr("text/plain"),
					TransferName: strPtr("file\x00name\ttab.txt"),
					TotalBytes:   100,
				},
			},
		},
	}

	outputPath := filepath.Join(dir, "sanitize.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	// Should not crash — sanitization prevents PDF issues
	fi, _ := os.Stat(outputPath)
	if fi.Size() == 0 {
		t.Error("PDF is empty")
	}
}
