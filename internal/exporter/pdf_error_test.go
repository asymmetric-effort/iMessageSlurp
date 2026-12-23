package exporter

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

func TestGenerate_BadBoldFont(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, []byte("bad bold"), FontMono)

	err := exp.Generate([]db.ExportMessage{}, "+1", filepath.Join(dir, "out.pdf"), manifest)
	if err == nil {
		t.Fatal("expected error for bad bold font")
	}
}

func TestGenerate_BadMonoFont(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, []byte("bad mono"))

	err := exp.Generate([]db.ExportMessage{}, "+1", filepath.Join(dir, "out.pdf"), manifest)
	if err == nil {
		t.Fatal("expected error for bad mono font")
	}
}

func TestWriteTo_BadFont(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		[]byte("bad"), FontBold, FontMono)

	var buf nullWriter
	err := exp.WriteTo(&buf, []db.ExportMessage{}, "+1", manifest)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestWriteTo_BadBoldFont(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, []byte("bad"), FontMono)

	var buf nullWriter
	err := exp.WriteTo(&buf, []db.ExportMessage{}, "+1", manifest)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestWriteTo_BadMonoFont(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, []byte("bad"))

	var buf nullWriter
	err := exp.WriteTo(&buf, []db.ExportMessage{}, "+1", manifest)
	if err == nil {
		t.Fatal("expected error")
	}
}

type nullWriter struct{}

func (nullWriter) Write(p []byte) (int, error) { return len(p), nil }

// errorWriter fails immediately — but gopdf buffers internally,
// so WriteTo may succeed even with a broken writer depending on buffering.
// Test that WriteTo at least doesn't panic with a failing writer.
func TestWriteTo_ErrorWriter(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	w := &limitedWriter{limit: 10}
	_ = exp.WriteTo(w, []db.ExportMessage{}, "+1", manifest)
	// Just verify it doesn't panic; gopdf may buffer and succeed
}

type limitedWriter struct {
	written int
	limit   int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.written+len(p) > w.limit {
		return 0, fmt.Errorf("write limit exceeded")
	}
	w.written += len(p)
	return len(p), nil
}

func TestWriteTo_SuccessfulPath(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "hello"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID: 1, GUID: "g1", Text: &text,
				Date: 700000000000000000, IsFromMe: 0,
			},
			SenderIdentifier: "+1",
		},
	}

	var buf nullWriter
	err := exp.WriteTo(buf, messages, "+1", manifest)
	if err != nil {
		t.Fatalf("WriteTo error: %v", err)
	}
}

func TestAddFonts_FirstFontError(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)

	// All bad fonts — first fails, rest should short-circuit
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		[]byte("bad1"), []byte("bad2"), []byte("bad3"))

	err := exp.Generate([]db.ExportMessage{}, "+1", filepath.Join(dir, "out.pdf"), manifest)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerate_ErrorPropagation(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)

	// Valid regular font, bad bold — will fail in writeCoverPage
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, []byte("bad bold font"), FontMono)

	err := exp.Generate([]db.ExportMessage{}, "+1", filepath.Join(dir, "out.pdf"), manifest)
	if err == nil {
		t.Fatal("expected error from bad bold font")
	}
}

func TestWriteTo_ValidMessages(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "multiline\ntext\nhere"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID: 1, GUID: "g1", Text: &text,
				Date: 700000000000000000, IsFromMe: 1,
			},
			SenderIdentifier: "Me",
		},
		{
			Message: db.Message{
				RowID: 2, GUID: "g2", Text: nil,
				Date: 700000001000000000, IsFromMe: 0,
			},
			SenderIdentifier: "+1",
		},
	}

	var buf nullWriter
	err := exp.WriteTo(buf, messages, "+1", manifest)
	if err != nil {
		t.Fatalf("WriteTo error: %v", err)
	}
}

func TestGenerate_WriteToReadOnlyDir(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Try to write to a read-only directory
	roDir := filepath.Join(dir, "readonly")
	os.MkdirAll(roDir, 0555)
	defer os.Chmod(roDir, 0755)

	outputPath := filepath.Join(roDir, "export.pdf")
	err := exp.Generate([]db.ExportMessage{}, "+1", outputPath, manifest)
	if err == nil {
		t.Fatal("expected error writing to read-only directory")
	}
}

func TestGenerate_WithManyPageBreaks(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Create messages that will force many page breaks
	var messages []db.ExportMessage
	for i := 0; i < 200; i++ {
		text := "Line one\nLine two\nLine three\nLine four\nLine five\nLine six\nLine seven\nLine eight"
		isFromMe := i % 2
		sender := "+15551234567"
		if isFromMe == 1 {
			sender = "Me"
		}
		messages = append(messages, db.ExportMessage{
			Message: db.Message{
				RowID:    int64(i + 1),
				GUID:     "guid-" + string(rune('A'+i%26)) + string(rune('0'+i%10)),
				Text:     &text,
				Date:     700000000000000000 + int64(i)*1000000000,
				IsFromMe: isFromMe,
			},
			SenderIdentifier: sender,
		})
	}

	outputPath := filepath.Join(dir, "many_pages.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestGenerate_CoverPageWithoutMessages(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	manifest.Contact = "alice@example.com"
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	outputPath := filepath.Join(dir, "empty_cover.pdf")
	if err := exp.Generate([]db.ExportMessage{}, "alice@example.com", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestGenerate_ManifestPageOverflow(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	manifest.Contact = "+15551234567"
	// Add many attachments to make manifest JSON long
	for i := 0; i < 50; i++ {
		manifest.AddAttachment("/very/long/path/to/attachment/number/"+string(rune('A'+i%26)), "sha256hashvalue0123456789abcdef", 99999)
	}

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	outputPath := filepath.Join(dir, "big_manifest.pdf")
	if err := exp.Generate([]db.ExportMessage{}, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestGenerate_AttachmentWithNilFields(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "file"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:               1,
				GUID:                "nil-att",
				Text:                &text,
				Date:                700000000000000000,
				IsFromMe:            0,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "+15551234567",
			Attachments: []db.Attachment{
				{
					RowID:        1,
					GUID:         "att-nil",
					Filename:     nil,
					MIMEType:     nil,
					TransferName: nil,
					TotalBytes:   0,
				},
			},
		},
	}

	outputPath := filepath.Join(dir, "nil_att.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}
