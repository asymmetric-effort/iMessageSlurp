package exporter

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

func TestProgressFunc_Called(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	var calls []int
	exp.SetProgressFunc(func(current, total int) {
		calls = append(calls, current)
	})

	text1 := "first"
	text2 := "second"
	text3 := "third"
	messages := []db.ExportMessage{
		{Message: db.Message{RowID: 1, GUID: "g1", Text: &text1, Date: 700000000000000000}, SenderIdentifier: "+1"},
		{Message: db.Message{RowID: 2, GUID: "g2", Text: &text2, Date: 700000001000000000, IsFromMe: 1}, SenderIdentifier: "Me"},
		{Message: db.Message{RowID: 3, GUID: "g3", Text: &text3, Date: 700000002000000000}, SenderIdentifier: "+1"},
	}

	outputPath := filepath.Join(dir, "progress.pdf")
	if err := exp.Generate(messages, "+1", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if len(calls) != 3 {
		t.Fatalf("expected 3 progress calls, got %d", len(calls))
	}
	if calls[0] != 1 || calls[1] != 2 || calls[2] != 3 {
		t.Errorf("progress calls = %v, want [1 2 3]", calls)
	}
}

func TestProgressFunc_Nil(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	// No progress func set — should not panic
	text := "hello"
	messages := []db.ExportMessage{
		{Message: db.Message{RowID: 1, GUID: "g1", Text: &text, Date: 700000000000000000}, SenderIdentifier: "+1"},
	}

	outputPath := filepath.Join(dir, "noprogress.pdf")
	if err := exp.Generate(messages, "+1", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
}

func TestProgressFunc_EmptyMessages(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "chat.db")
	os.WriteFile(dbFile, []byte("test"), 0644)

	manifest, _ := forensic.NewManifest("1.0.0", "test", dbFile)
	formatter := NewFormatterWithTZ(time.UTC)
	exp := NewExporter(formatter, nil, "1.0.0", "test",
		FontRegular, FontBold, FontMono)

	called := false
	exp.SetProgressFunc(func(current, total int) {
		called = true
	})

	outputPath := filepath.Join(dir, "empty.pdf")
	if err := exp.Generate([]db.ExportMessage{}, "+1", outputPath, manifest); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if called {
		t.Error("progress should not be called for empty messages")
	}
}
