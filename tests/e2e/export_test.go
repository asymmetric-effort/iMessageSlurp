//go:build e2e

package e2e

import (
	"bytes"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

var binaryPath string

func TestMain(m *testing.M) {
	// Build the binary
	tmpDir, err := os.MkdirTemp("", "imessageslurp-e2e-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmpDir)

	binaryPath = filepath.Join(tmpDir, "iMessageSlurp")
	cmd := exec.Command("go", "build", "-o", binaryPath, ".")
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("build failed: " + string(out) + ": " + err.Error())
	}

	os.Exit(m.Run())
}

func createE2ETestDB(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "chat.db")

	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer sqlDB.Close()

	sqlData, err := os.ReadFile(filepath.Join("..", "..", "testdata", "create_test_db.sql"))
	if err != nil {
		t.Fatalf("read SQL fixture: %v", err)
	}

	if _, err := sqlDB.Exec(string(sqlData)); err != nil {
		t.Fatalf("exec SQL: %v", err)
	}

	return dbPath
}

func TestE2E_ExportSingleContact(t *testing.T) {
	dbPath := createE2ETestDB(t)
	outDir := t.TempDir()
	outFile := filepath.Join(outDir, "export.pdf")

	cmd := exec.Command(binaryPath, "export",
		"--contact", "+15551234567",
		"--output", outFile,
		"--db-path", dbPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("export failed: %v\nstderr: %s", err, stderr.String())
	}

	// Verify PDF exists and is valid
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read PDF: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Error("output is not a valid PDF")
	}
	if len(data) < 1000 {
		t.Errorf("PDF seems too small: %d bytes", len(data))
	}

	// Verify stderr output
	if !strings.Contains(stderr.String(), "Exported") {
		t.Errorf("expected export message in stderr, got: %s", stderr.String())
	}
}

func TestE2E_ExportAllContacts(t *testing.T) {
	dbPath := createE2ETestDB(t)
	outDir := filepath.Join(t.TempDir(), "exports")

	cmd := exec.Command(binaryPath, "export",
		"--all",
		"--output", outDir,
		"--db-path", dbPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("export --all failed: %v\nstderr: %s", err, stderr.String())
	}

	// Verify output directory
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("read output dir: %v", err)
	}

	pdfCount := 0
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".pdf" {
			pdfCount++
			// Verify each PDF
			data, err := os.ReadFile(filepath.Join(outDir, entry.Name()))
			if err != nil {
				t.Errorf("read %s: %v", entry.Name(), err)
				continue
			}
			if !bytes.HasPrefix(data, []byte("%PDF")) {
				t.Errorf("%s is not a valid PDF", entry.Name())
			}
		}
	}

	if pdfCount != 2 {
		t.Errorf("expected 2 PDFs, got %d", pdfCount)
	}
}

func TestE2E_VersionSubcommand(t *testing.T) {
	cmd := exec.Command(binaryPath, "version")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("version subcommand failed: %v", err)
	}
	output := string(out)
	if !strings.Contains(output, "iMessageSlurp v") {
		t.Errorf("version output should contain 'iMessageSlurp v', got: %s", output)
	}
}

func TestE2E_VersionFlag(t *testing.T) {
	cmd := exec.Command(binaryPath, "--version")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("--version flag failed: %v", err)
	}
	output := string(out)
	if !strings.Contains(output, "iMessageSlurp version v") {
		t.Errorf("--version output should contain semver, got: %s", output)
	}
}

func TestE2E_ContactNotFound(t *testing.T) {
	dbPath := createE2ETestDB(t)

	cmd := exec.Command(binaryPath, "export",
		"--contact", "+10000000000",
		"--output", filepath.Join(t.TempDir(), "out.pdf"),
		"--db-path", dbPath)

	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for non-existent contact")
	}
}

func TestE2E_MissingDB(t *testing.T) {
	cmd := exec.Command(binaryPath, "export",
		"--contact", "+15551234567",
		"--output", filepath.Join(t.TempDir(), "out.pdf"),
		"--db-path", "/nonexistent/chat.db")

	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for missing DB")
	}
}

func TestE2E_NoFlags(t *testing.T) {
	cmd := exec.Command(binaryPath, "export", "--output", "out.pdf")
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error when neither --contact nor --all is specified")
	}
}

func TestE2E_MutuallyExclusiveFlags(t *testing.T) {
	cmd := exec.Command(binaryPath, "export",
		"--contact", "+15551234567",
		"--all",
		"--output", "out.pdf")
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for mutually exclusive flags")
	}
}

func TestE2E_Help(t *testing.T) {
	cmd := exec.Command(binaryPath, "--help")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("help failed: %v", err)
	}
	if !strings.Contains(string(out), "Export iMessage conversations") {
		t.Errorf("unexpected help output: %s", out)
	}
}
