package cmd

import (
	"archive/zip"
	"fmt"
	"io"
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
	contact         string
	allFlag         bool
	outputPath      string
	withAttachments bool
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
	exportCmd.Flags().BoolVar(&withAttachments, "with-attachments", false,
		"copy attachment files to an attachments/ subdirectory next to the PDF")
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
		return exportAll(reader, exp, attachReader)
	}
	return exportContact(reader, exp, attachReader)
}

func exportContact(reader db.Reader, exp *exporter.Exporter, attachReader *attachment.Reader) error {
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

	// Copy and zip attachments if requested
	if withAttachments {
		baseName := strings.TrimSuffix(outputPath, filepath.Ext(outputPath))
		attachDir := baseName + "_attachments"
		copied, err := copyAttachments(messages, attachReader, attachDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: attachment copy error: %v\n", err)
		} else if copied > 0 {
			zipPath := baseName + "_attachments.zip"
			if err := zipDirectory(attachDir, zipPath); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to zip attachments: %v\n", err)
			} else {
				os.RemoveAll(attachDir)
				fmt.Fprintf(os.Stderr, "  Archived %d attachments to %s\n", copied, zipPath)
			}
		}
	}

	// Finalize manifest with PDF hash
	if err := manifest.Finalize(outputPath); err != nil {
		return fmt.Errorf("finalize manifest: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Exported %d messages for %s to %s\n", len(messages), contact, outputPath)
	return nil
}

func exportAll(reader db.Reader, exp *exporter.Exporter, attachReader *attachment.Reader) error {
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

		if withAttachments {
			baseName := filepath.Join(outputPath, sanitizeFilename(handle.ID))
			attachDir := baseName + "_attachments"
			copied, copyErr := copyAttachments(messages, attachReader, attachDir)
			if copyErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: [%s] attachment copy error: %v\n", handle.ID, copyErr)
			} else if copied > 0 {
				zipPath := baseName + "_attachments.zip"
				if zipErr := zipDirectory(attachDir, zipPath); zipErr != nil {
					fmt.Fprintf(os.Stderr, "Warning: [%s] failed to zip: %v\n", handle.ID, zipErr)
				} else {
					os.RemoveAll(attachDir)
					fmt.Fprintf(os.Stderr, "  Archived %d attachments for %s\n", copied, handle.ID)
				}
			}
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

// copyAttachments copies all attachment files from the message list into destDir.
// Files are named by their transfer name (or GUID if unnamed).
// Returns the number of files successfully copied.
func copyAttachments(messages []db.ExportMessage, attachReader *attachment.Reader, destDir string) (int, error) {
	if attachReader == nil {
		return 0, nil
	}

	// Collect all attachments that have filenames
	type attachRef struct {
		dbFilename string
		name       string
	}
	var refs []attachRef
	for _, msg := range messages {
		for _, att := range msg.Attachments {
			if att.Filename == nil {
				continue
			}
			name := att.GUID
			if att.TransferName != nil {
				name = *att.TransferName
			}
			refs = append(refs, attachRef{dbFilename: *att.Filename, name: name})
		}
	}

	if len(refs) == 0 {
		return 0, nil
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return 0, fmt.Errorf("create attachments directory: %w", err)
	}

	copied := 0
	seen := make(map[string]int) // handle duplicate filenames
	for _, ref := range refs {
		data, _, err := attachReader.Read(ref.dbFilename, "")
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: skipping %s: %v\n", ref.name, err)
			continue
		}

		destName := ref.name
		if count, exists := seen[destName]; exists {
			ext := filepath.Ext(destName)
			base := strings.TrimSuffix(destName, ext)
			destName = fmt.Sprintf("%s_%d%s", base, count+1, ext)
		}
		seen[ref.name]++

		destPath := filepath.Join(destDir, destName)
		if err := os.WriteFile(destPath, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: failed to write %s: %v\n", destName, err)
			continue
		}
		copied++
	}

	return copied, nil
}

// zipDirectory compresses the contents of srcDir into a .zip file at zipPath,
// then removes srcDir.
func zipDirectory(srcDir, zipPath string) error {
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("create zip file: %w", err)
	}
	defer zipFile.Close()

	w := zip.NewWriter(zipFile)
	defer w.Close()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}

		relPath, _ := filepath.Rel(srcDir, path) // cannot fail: path is under srcDir
		header, _ := zip.FileInfoHeader(info)     // cannot fail: info is valid from Walk
		header.Name = relPath
		header.Method = zip.Deflate

		writer, err := w.CreateHeader(header)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})
}

// sanitizeFilename replaces characters unsafe for filenames.
var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9@._+-]`)

func sanitizeFilename(s string) string {
	return unsafeChars.ReplaceAllString(s, "_")
}
