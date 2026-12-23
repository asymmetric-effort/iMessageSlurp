package forensic

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ManifestEntry records a file's identity for forensic chain-of-custody.
type ManifestEntry struct {
	Type      string `json:"type"`
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
}

// DateRange records the time span of exported messages.
type DateRange struct {
	Earliest time.Time `json:"earliest"`
	Latest   time.Time `json:"latest"`
}

// ExportManifest records all forensic metadata for an export operation.
type ExportManifest struct {
	ToolVersion  string          `json:"tool_version"`
	ToolCommit   string          `json:"tool_commit"`
	ExportTime   time.Time       `json:"export_time"`
	SourceDB     ManifestEntry   `json:"source_db"`
	Contact      string          `json:"contact"`
	MessageCount int             `json:"message_count"`
	DateRange    DateRange       `json:"date_range"`
	Attachments        []ManifestEntry `json:"attachments"`
	AttachmentWarnings []string        `json:"attachment_warnings,omitempty"`
	ExportPDF          ManifestEntry   `json:"export_pdf"`
}

// HashFileFunc is the function used to hash files. Overridable in tests.
var HashFileFunc = HashFile

// NewManifest creates a new manifest, immediately hashing the source database
// to establish the forensic baseline.
func NewManifest(version, commit, dbPath string) (*ExportManifest, error) {
	fi, err := os.Stat(dbPath)
	if err != nil {
		return nil, fmt.Errorf("stat source database: %w", err)
	}

	dbHash, err := HashFileFunc(dbPath)
	if err != nil {
		return nil, fmt.Errorf("hash source database: %w", err)
	}

	return &ExportManifest{
		ToolVersion: version,
		ToolCommit:  commit,
		ExportTime:  time.Now().UTC(),
		SourceDB: ManifestEntry{
			Type:      "source_db",
			Path:      dbPath,
			SHA256:    dbHash,
			SizeBytes: fi.Size(),
		},
		Attachments: []ManifestEntry{},
	}, nil
}

// AddAttachment records an attachment's hash in the manifest.
func (m *ExportManifest) AddAttachment(path, sha256Hash string, sizeBytes int64) {
	m.Attachments = append(m.Attachments, ManifestEntry{
		Type:      "attachment",
		Path:      path,
		SHA256:    sha256Hash,
		SizeBytes: sizeBytes,
	})
}

// Finalize computes the hash of the generated PDF and records it.
func (m *ExportManifest) Finalize(pdfPath string) error {
	fi, err := os.Stat(pdfPath)
	if err != nil {
		return fmt.Errorf("stat export PDF: %w", err)
	}

	pdfHash, err := HashFileFunc(pdfPath)
	if err != nil {
		return fmt.Errorf("hash export PDF: %w", err)
	}

	m.ExportPDF = ManifestEntry{
		Type:      "export_pdf",
		Path:      pdfPath,
		SHA256:    pdfHash,
		SizeBytes: fi.Size(),
	}
	return nil
}

// JSON returns the manifest as indented JSON bytes.
func (m *ExportManifest) JSON() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}
