package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/exporter"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
)

var (
	contact    string
	allFlag    bool
	outputPath string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export iMessage conversations to PDF",
	Long: `Export iMessage conversations from the local chat.db database to PDF files
with full forensic metadata including SHA256 hashes and chain-of-custody manifests.

Export a single contact:
  iMessageSlurp export --contact "+15551234567" --output ./export.pdf

Export all contacts:
  iMessageSlurp export --all --output ./exports/`,
	PreRunE: validateExportFlags,
	RunE:    runExport,
}

func init() {
	exportCmd.Flags().StringVar(&contact, "contact", "",
		"phone number or email of the contact to export")
	exportCmd.Flags().BoolVar(&allFlag, "all", false,
		"export conversations for all contacts")
	exportCmd.Flags().StringVar(&outputPath, "output", "",
		"output file path (single contact) or directory (--all)")
	_ = exportCmd.MarkFlagRequired("output")
	rootCmd.AddCommand(exportCmd)
}

func validateExportFlags(cmd *cobra.Command, args []string) error {
	if contact == "" && !allFlag {
		return fmt.Errorf("either --contact or --all must be specified")
	}
	if contact != "" && allFlag {
		return fmt.Errorf("--contact and --all are mutually exclusive")
	}
	if allFlag && strings.HasSuffix(strings.ToLower(outputPath), ".pdf") {
		return fmt.Errorf("--output must be a directory path when using --all")
	}
	if !allFlag && !strings.HasSuffix(strings.ToLower(outputPath), ".pdf") {
		return fmt.Errorf("--output must end with .pdf when exporting a single contact")
	}
	return nil
}

func runExport(cmd *cobra.Command, args []string) error {
	// Open database
	reader, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	// Create attachment reader
	attachReader, err := attachment.NewReader(attachment.OSFileSystem{})
	if err != nil {
		return fmt.Errorf("initialize attachment reader: %w", err)
	}

	// Create formatter and exporter
	formatter := exporter.NewFormatter()
	exp := exporter.NewExporter(formatter, attachReader, version, commitHash,
		exporter.FontRegular, exporter.FontBold, exporter.FontMono)

	exp.SetProgressFunc(func(current, total int) {
		fmt.Fprintf(os.Stderr, "\r  Processing message %d / %d", current, total)
		if current == total {
			fmt.Fprintln(os.Stderr)
		}
	})

	if allFlag {
		return exportAll(reader, exp)
	}
	return exportContact(reader, exp)
}

func exportContact(reader db.Reader, exp *exporter.Exporter) error {
	// Create forensic manifest
	manifest, err := forensic.NewManifest(version, commitHash, reader.DBFilePath())
	if err != nil {
		return fmt.Errorf("create manifest: %w", err)
	}

	handle, err := reader.GetHandleByID(contact)
	if err != nil {
		return err
	}

	messages, err := reader.GetMessagesForHandle(handle.RowID)
	if err != nil {
		return fmt.Errorf("get messages: %w", err)
	}

	manifest.Contact = contact
	manifest.MessageCount = len(messages)
	if len(messages) > 0 {
		manifest.DateRange.Earliest = db.CoreDataToTime(messages[0].Date)
		manifest.DateRange.Latest = db.CoreDataToTime(messages[len(messages)-1].Date)
	}

	// Ensure output directory exists
	if dir := filepath.Dir(outputPath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
	}

	exp.ResetWarnings()
	if err := exp.Generate(messages, contact, outputPath, manifest); err != nil {
		return fmt.Errorf("generate PDF: %w", err)
	}

	// Surface attachment warnings
	for _, w := range exp.AttachmentWarnings() {
		fmt.Fprintf(os.Stderr, "Warning: attachment issue: %s\n", w)
	}

	// Finalize manifest with PDF hash
	if err := manifest.Finalize(outputPath); err != nil {
		return fmt.Errorf("finalize manifest: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Exported %d messages for %s to %s\n", len(messages), contact, outputPath)
	return nil
}

func exportAll(reader db.Reader, exp *exporter.Exporter) error {
	// Ensure output directory exists
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	handles, err := reader.ListHandles()
	if err != nil {
		return fmt.Errorf("list handles: %w", err)
	}

	exported := 0
	for _, handle := range handles {
		messages, err := reader.GetMessagesForHandle(handle.RowID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to get messages for %s: %v\n", handle.ID, err)
			continue
		}
		if len(messages) == 0 {
			if verbose {
				fmt.Fprintf(os.Stderr, "Skipping %s (no messages)\n", handle.ID)
			}
			continue
		}

		// Create per-contact manifest
		manifest, err := forensic.NewManifest(version, commitHash, reader.DBFilePath())
		if err != nil {
			return fmt.Errorf("create manifest for %s: %w", handle.ID, err)
		}
		manifest.Contact = handle.ID
		manifest.MessageCount = len(messages)
		manifest.DateRange.Earliest = db.CoreDataToTime(messages[0].Date)
		manifest.DateRange.Latest = db.CoreDataToTime(messages[len(messages)-1].Date)

		filename := sanitizeFilename(handle.ID) + ".pdf"
		pdfPath := filepath.Join(outputPath, filename)

		exp.ResetWarnings()
		if err := exp.Generate(messages, handle.ID, pdfPath, manifest); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to export %s: %v\n", handle.ID, err)
			continue
		}

		for _, w := range exp.AttachmentWarnings() {
			fmt.Fprintf(os.Stderr, "Warning: [%s] attachment issue: %s\n", handle.ID, w)
		}

		if err := manifest.Finalize(pdfPath); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to finalize manifest for %s: %v\n", handle.ID, err)
		}

		exported++
		fmt.Fprintf(os.Stderr, "Exported %d messages for %s\n", len(messages), handle.ID)
	}

	fmt.Fprintf(os.Stderr, "\nExported %d conversations to %s\n", exported, outputPath)
	return nil
}

// sanitizeFilename replaces characters unsafe for filenames.
var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9@._+-]`)

func sanitizeFilename(s string) string {
	return unsafeChars.ReplaceAllString(s, "_")
}
