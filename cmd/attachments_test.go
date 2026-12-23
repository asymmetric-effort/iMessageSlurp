package cmd

import (
	"archive/zip"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	_ "modernc.org/sqlite"
)

func TestCopyAttachments_NilReader(t *testing.T) {
	copied, err := copyAttachments(nil, nil, "/tmp/test")
	if err != nil {
		t.Fatal(err)
	}
	if copied != 0 {
		t.Errorf("expected 0 copied, got %d", copied)
	}
}

func TestCopyAttachments_NoAttachments(t *testing.T) {
	text := "hello"
	messages := []db.ExportMessage{
		{Message: db.Message{GUID: "g1", Text: &text}},
	}
	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, "/tmp")
	copied, err := copyAttachments(messages, r, filepath.Join(t.TempDir(), "att"))
	if err != nil {
		t.Fatal(err)
	}
	if copied != 0 {
		t.Errorf("expected 0 copied, got %d", copied)
	}
}

func TestCopyAttachments_WithFiles(t *testing.T) {
	dir := t.TempDir()
	// Create a fake attachment file
	attDir := filepath.Join(dir, "Library", "Messages", "Attachments")
	os.MkdirAll(attDir, 0755)
	attFile := filepath.Join(attDir, "photo.jpg")
	os.WriteFile(attFile, []byte("fake jpeg data"), 0644)

	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, dir)

	fname := "~/Library/Messages/Attachments/photo.jpg"
	tname := "photo.jpg"
	messages := []db.ExportMessage{
		{
			Message: db.Message{GUID: "g1", CacheHasAttachments: 1},
			Attachments: []db.Attachment{
				{GUID: "a1", Filename: &fname, TransferName: &tname, TotalBytes: 14},
			},
		},
	}

	destDir := filepath.Join(dir, "output_attachments")
	copied, err := copyAttachments(messages, r, destDir)
	if err != nil {
		t.Fatal(err)
	}
	if copied != 1 {
		t.Fatalf("expected 1 copied, got %d", copied)
	}

	// Verify file exists
	data, err := os.ReadFile(filepath.Join(destDir, "photo.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "fake jpeg data" {
		t.Errorf("content mismatch")
	}
}

func TestCopyAttachments_DuplicateNames(t *testing.T) {
	dir := t.TempDir()
	attDir := filepath.Join(dir, "Library", "Messages", "Attachments")
	os.MkdirAll(attDir, 0755)
	os.WriteFile(filepath.Join(attDir, "a.jpg"), []byte("file1"), 0644)
	os.WriteFile(filepath.Join(attDir, "b.jpg"), []byte("file2"), 0644)

	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, dir)

	f1 := "~/Library/Messages/Attachments/a.jpg"
	f2 := "~/Library/Messages/Attachments/b.jpg"
	sameName := "photo.jpg"
	messages := []db.ExportMessage{
		{
			Message: db.Message{GUID: "g1"},
			Attachments: []db.Attachment{
				{GUID: "a1", Filename: &f1, TransferName: &sameName},
				{GUID: "a2", Filename: &f2, TransferName: &sameName},
			},
		},
	}

	destDir := filepath.Join(dir, "att")
	copied, err := copyAttachments(messages, r, destDir)
	if err != nil {
		t.Fatal(err)
	}
	if copied != 2 {
		t.Fatalf("expected 2 copied, got %d", copied)
	}

	// Should have photo.jpg and photo_2.jpg
	if _, err := os.Stat(filepath.Join(destDir, "photo.jpg")); err != nil {
		t.Error("photo.jpg missing")
	}
	if _, err := os.Stat(filepath.Join(destDir, "photo_2.jpg")); err != nil {
		t.Error("photo_2.jpg missing")
	}
}

func TestCopyAttachments_MissingFile(t *testing.T) {
	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, "/nonexistent")

	fname := "~/Library/Messages/Attachments/missing.jpg"
	tname := "missing.jpg"
	messages := []db.ExportMessage{
		{
			Message: db.Message{GUID: "g1"},
			Attachments: []db.Attachment{
				{GUID: "a1", Filename: &fname, TransferName: &tname},
			},
		},
	}

	destDir := filepath.Join(t.TempDir(), "att")
	copied, err := copyAttachments(messages, r, destDir)
	if err != nil {
		t.Fatal(err)
	}
	if copied != 0 {
		t.Errorf("expected 0 copied for missing file, got %d", copied)
	}
}

func TestZipDirectory(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("aaa"), 0644)
	os.WriteFile(filepath.Join(srcDir, "b.txt"), []byte("bbb"), 0644)

	zipPath := filepath.Join(dir, "out.zip")
	if err := zipDirectory(srcDir, zipPath); err != nil {
		t.Fatal(err)
	}

	// Verify zip contents
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	names := make(map[string]bool)
	for _, f := range r.File {
		names[f.Name] = true
	}

	if !names["a.txt"] {
		t.Error("a.txt missing from zip")
	}
	if !names["b.txt"] {
		t.Error("b.txt missing from zip")
	}
	if len(r.File) != 2 {
		t.Errorf("expected 2 files in zip, got %d", len(r.File))
	}
}

func TestRunExport_WithAttachments(t *testing.T) {
	dir := t.TempDir()
	// Create test DB with an attachment
	dbFilePath := createExportTestDBWithAttachment(t, dir)

	// Override home dir so attachment reader resolves ~/Library/... to our temp dir
	origHome := attachment.UserHomeDirFunc
	defer func() { attachment.UserHomeDirFunc = origHome }()
	attachment.UserHomeDirFunc = func() (string, error) { return dir, nil }

	dbPath = dbFilePath
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(dir, "output", "export.pdf")
	withAttachments = true
	version = "test"
	commitHash = "test123"
	defer func() { withAttachments = false }()

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport error: %v", err)
	}

	// Should have a zip file next to the PDF
	zipPath := filepath.Join(dir, "output", "export_attachments.zip")
	if _, err := os.Stat(zipPath); err != nil {
		t.Errorf("expected zip file at %s: %v", zipPath, err)
	}

	// Uncompressed dir should be removed
	attachDir := filepath.Join(dir, "output", "export_attachments")
	if _, err := os.Stat(attachDir); !os.IsNotExist(err) {
		t.Error("uncompressed attachments dir should be removed after zipping")
	}
}

func TestRunExport_AllWithAttachments(t *testing.T) {
	dir := t.TempDir()
	dbFilePath := createExportTestDBWithAttachment(t, dir)

	origHome := attachment.UserHomeDirFunc
	defer func() { attachment.UserHomeDirFunc = origHome }()
	attachment.UserHomeDirFunc = func() (string, error) { return dir, nil }

	dbPath = dbFilePath
	contact = ""
	allFlag = true
	outputPath = filepath.Join(dir, "exports")
	withAttachments = true
	version = "test"
	commitHash = "test123"
	defer func() { withAttachments = false }()

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport error: %v", err)
	}

	// Should have at least one zip file
	entries, _ := os.ReadDir(filepath.Join(dir, "exports"))
	zipCount := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".zip" {
			zipCount++
		}
	}
	if zipCount == 0 {
		t.Error("expected at least one attachments zip file")
	}
}

func createExportTestDBWithAttachment(t *testing.T, dir string) string {
	t.Helper()

	// Create attachment file on "disk"
	attDir := filepath.Join(dir, "Library", "Messages", "Attachments")
	os.MkdirAll(attDir, 0755)
	os.WriteFile(filepath.Join(attDir, "photo.jpg"), []byte("jpeg data"), 0644)

	dbFilePath := filepath.Join(dir, "chat.db")
	sqlDB, err := sql.Open("sqlite", dbFilePath)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	attPath := "~/Library/Messages/Attachments/photo.jpg"
	ddl := `
	CREATE TABLE handle (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL, country TEXT, service TEXT NOT NULL);
	CREATE TABLE message (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, text TEXT, handle_id INTEGER DEFAULT 0, service TEXT, date INTEGER DEFAULT 0, date_read INTEGER DEFAULT 0, date_delivered INTEGER DEFAULT 0, is_from_me INTEGER DEFAULT 0, cache_has_attachments INTEGER DEFAULT 0, associated_message_guid TEXT, attributedBody BLOB);
	CREATE TABLE chat (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, chat_identifier TEXT, display_name TEXT);
	CREATE TABLE chat_message_join (chat_id INTEGER, message_id INTEGER, PRIMARY KEY (chat_id, message_id));
	CREATE TABLE chat_handle_join (chat_id INTEGER, handle_id INTEGER, PRIMARY KEY (chat_id, handle_id));
	CREATE TABLE attachment (ROWID INTEGER PRIMARY KEY AUTOINCREMENT, guid TEXT NOT NULL UNIQUE, filename TEXT, mime_type TEXT, transfer_name TEXT, total_bytes INTEGER DEFAULT 0, created_date INTEGER DEFAULT 0);
	CREATE TABLE message_attachment_join (message_id INTEGER, attachment_id INTEGER, PRIMARY KEY (message_id, attachment_id));
	INSERT INTO handle (ROWID, id, service) VALUES (1, '+15551234567', 'iMessage');
	INSERT INTO message (ROWID, guid, text, handle_id, service, date, is_from_me, cache_has_attachments) VALUES (1, 'g1', 'Look at this photo', 1, 'iMessage', 700000000000000000, 0, 1);
	`
	if _, err := sqlDB.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	// Insert attachment separately to use the path variable
	if _, err := sqlDB.Exec(`INSERT INTO attachment (ROWID, guid, filename, mime_type, transfer_name, total_bytes) VALUES (1, 'a1', ?, 'image/jpeg', 'photo.jpg', 9)`, attPath); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO message_attachment_join VALUES (1, 1)`); err != nil {
		t.Fatal(err)
	}
	return dbFilePath
}

func TestCopyAttachments_MkdirError(t *testing.T) {
	dir := t.TempDir()
	blockFile := filepath.Join(dir, "blocked")
	os.WriteFile(blockFile, []byte("x"), 0644)

	fname := "~/Library/Messages/Attachments/photo.jpg"
	tname := "photo.jpg"
	messages := []db.ExportMessage{
		{Attachments: []db.Attachment{{GUID: "a1", Filename: &fname, TransferName: &tname}}},
	}
	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, dir)

	_, err := copyAttachments(messages, r, filepath.Join(blockFile, "sub"))
	if err == nil {
		t.Fatal("expected error creating dir inside a file")
	}
}

func TestCopyAttachments_NilFilename(t *testing.T) {
	messages := []db.ExportMessage{
		{Attachments: []db.Attachment{{GUID: "a1", Filename: nil}}},
	}
	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, "/tmp")
	copied, err := copyAttachments(messages, r, filepath.Join(t.TempDir(), "att"))
	if err != nil {
		t.Fatal(err)
	}
	if copied != 0 {
		t.Errorf("expected 0 for nil filename, got %d", copied)
	}
}

func TestZipDirectory_NonexistentSrc(t *testing.T) {
	err := zipDirectory("/nonexistent", filepath.Join(t.TempDir(), "out.zip"))
	if err == nil {
		t.Fatal("expected error for nonexistent source")
	}
}

func TestZipDirectory_UnwritableDest(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("data"), 0644)

	err := zipDirectory(srcDir, "/nonexistent/dir/out.zip")
	if err == nil {
		t.Fatal("expected error for unwritable dest")
	}
}

func TestRunExport_WithAttachments_NoAttachmentFiles(t *testing.T) {
	// DB has no attachments — withAttachments should be a no-op
	testDB := createExportTestDB(t)

	dbPath = testDB
	contact = "+15551234567"
	allFlag = false
	outputPath = filepath.Join(t.TempDir(), "out.pdf")
	withAttachments = true
	version = "test"
	commitHash = "test123"
	defer func() { withAttachments = false }()

	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("export with no attachments should succeed: %v", err)
	}
}

func TestZipDirectory_UnreadableFile(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	os.MkdirAll(srcDir, 0755)
	unreadable := filepath.Join(srcDir, "noperm.txt")
	os.WriteFile(unreadable, []byte("secret"), 0000)
	defer os.Chmod(unreadable, 0644)

	zipPath := filepath.Join(dir, "fail.zip")
	err := zipDirectory(srcDir, zipPath)
	if err == nil {
		t.Fatal("expected error zipping unreadable file")
	}
}

func TestCopyAttachments_WriteError(t *testing.T) {
	dir := t.TempDir()
	attDir := filepath.Join(dir, "Library", "Messages", "Attachments")
	os.MkdirAll(attDir, 0755)
	os.WriteFile(filepath.Join(attDir, "photo.jpg"), []byte("data"), 0644)

	r := attachment.NewReaderWithHome(attachment.OSFileSystem{}, dir)

	fname := "~/Library/Messages/Attachments/photo.jpg"
	tname := "photo.jpg"
	messages := []db.ExportMessage{
		{Attachments: []db.Attachment{{GUID: "a1", Filename: &fname, TransferName: &tname}}},
	}

	// Make dest dir read-only so WriteFile fails
	destDir := filepath.Join(dir, "readonly_att")
	os.MkdirAll(destDir, 0555)
	defer os.Chmod(destDir, 0755)

	copied, err := copyAttachments(messages, r, destDir)
	// Should not return error (warnings are printed), but copied should be 0
	if err != nil {
		t.Logf("copyAttachments error (may be expected): %v", err)
	}
	if copied != 0 {
		t.Errorf("expected 0 copied to read-only dir, got %d", copied)
	}
}

func TestZipDirectory_Empty(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "empty")
	os.MkdirAll(srcDir, 0755)

	zipPath := filepath.Join(dir, "empty.zip")
	if err := zipDirectory(srcDir, zipPath); err != nil {
		t.Fatal(err)
	}

	r, _ := zip.OpenReader(zipPath)
	defer r.Close()
	if len(r.File) != 0 {
		t.Errorf("expected 0 files, got %d", len(r.File))
	}
}
