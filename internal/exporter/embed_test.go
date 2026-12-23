package exporter

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

// createTestJPEG generates a small valid JPEG image.
func createTestJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for x := 0; x < 100; x++ {
		for y := 0; y < 100; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 50}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// createTestPNG generates a small valid PNG image.
func createTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	for x := 0; x < 50; x++ {
		for y := 0; y < 50; y++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type embedMockFS struct {
	files map[string][]byte
}

func (m *embedMockFS) ReadFile(path string) ([]byte, error) {
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}

func (m *embedMockFS) Stat(path string) (os.FileInfo, error) {
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	tmp := filepath.Join(os.TempDir(), "embedtest")
	_ = os.WriteFile(tmp, data, 0644)
	defer os.Remove(tmp)
	return os.Stat(tmp)
}

func TestGenerate_WithRealJPEG(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)

	jpegData := createTestJPEG(t)
	jpegPath := "/home/testuser/Library/Messages/Attachments/photo.jpg"

	mockFS := &embedMockFS{files: map[string][]byte{jpegPath: jpegData}}
	attachReader := attachment.NewReaderWithHome(mockFS, "/home/testuser")

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, attachReader, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "Look at this!"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:               1,
				GUID:                "embed-jpeg-001",
				Text:                &text,
				Date:                700000000000000000,
				IsFromMe:            0,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "+15551234567",
			Attachments: []db.Attachment{
				{
					RowID:        1,
					GUID:         "att-jpeg",
					Filename:     strPtr("~/Library/Messages/Attachments/photo.jpg"),
					MIMEType:     strPtr("image/jpeg"),
					TransferName: strPtr("photo.jpg"),
					TotalBytes:   int64(len(jpegData)),
				},
			},
		},
	}

	outputPath := filepath.Join(dir, "embed_jpeg.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	fi, _ := os.Stat(outputPath)
	if fi.Size() < 1000 {
		t.Errorf("PDF too small for embedded JPEG: %d bytes", fi.Size())
	}
}

func TestGenerate_WithRealPNG(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)

	pngData := createTestPNG(t)
	pngPath := "/home/testuser/Library/Messages/Attachments/img.png"

	mockFS := &embedMockFS{files: map[string][]byte{pngPath: pngData}}
	attachReader := attachment.NewReaderWithHome(mockFS, "/home/testuser")

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, attachReader, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	text := "PNG image"
	messages := []db.ExportMessage{
		{
			Message: db.Message{
				RowID:               1,
				GUID:                "embed-png-001",
				Text:                &text,
				Date:                700000000000000000,
				IsFromMe:            1,
				CacheHasAttachments: 1,
			},
			SenderIdentifier: "Me",
			Attachments: []db.Attachment{
				{
					RowID:        1,
					GUID:         "att-png",
					Filename:     strPtr("~/Library/Messages/Attachments/img.png"),
					MIMEType:     strPtr("image/png"),
					TransferName: strPtr("image.png"),
					TotalBytes:   int64(len(pngData)),
				},
			},
		},
	}

	outputPath := filepath.Join(dir, "embed_png.pdf")
	if err := exp.Generate(messages, "+15551234567", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestEmbedImage_ErroredContext(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// Create a context already in error state
	p := &pdfCtx{err: os.ErrClosed}
	exp.embedImage(p, createTestJPEG(t), marginLeft)
	// Should be a no-op, not panic
}

func TestWriteMessageText_ErroredContext(t *testing.T) {
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	p := &pdfCtx{err: os.ErrClosed}
	exp.writeMessageText(p, "test text", marginLeft)
	// Should be a no-op
}
