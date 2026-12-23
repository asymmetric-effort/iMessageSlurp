package exporter

import (
	"fmt"
	"strings"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
)

// Formatter converts message data into display-ready strings.
type Formatter struct {
	TimeZone *time.Location
}

// NewFormatter creates a formatter using the local timezone.
func NewFormatter() *Formatter {
	return &Formatter{TimeZone: time.Local}
}

// NewFormatterWithTZ creates a formatter with a specific timezone.
func NewFormatterWithTZ(tz *time.Location) *Formatter {
	return &Formatter{TimeZone: tz}
}

// FormatTimestamp converts a Core Data timestamp to a human-readable string.
func (f *Formatter) FormatTimestamp(coreDataNanos int64) string {
	t := db.CoreDataToTime(coreDataNanos)
	if t.IsZero() {
		return "(no timestamp)"
	}
	return t.In(f.TimeZone).Format("2006-01-02 15:04:05 MST")
}

// FormatSender returns the display name for a message sender.
func (f *Formatter) FormatSender(msg db.ExportMessage) string {
	if msg.IsFromMe == 1 {
		return "Me"
	}
	return msg.SenderIdentifier
}

// FormatMessageLine returns a single formatted message line.
func (f *Formatter) FormatMessageLine(msg db.ExportMessage) string {
	ts := f.FormatTimestamp(msg.Date)
	sender := f.FormatSender(msg)
	text := "(no text)"
	if dt := msg.DisplayText(); dt != nil {
		text = *dt
	}
	return fmt.Sprintf("[%s] %s: %s", ts, sender, text)
}

// FormatAttachmentInfo formats attachment metadata for display.
func (f *Formatter) FormatAttachmentInfo(name string, sizeBytes int64, sha256 string) string {
	return fmt.Sprintf("[Attachment: %s, %s, SHA256: %s]", name, FormatBytes(sizeBytes), sha256)
}

// SanitizeText removes or replaces characters problematic for PDF rendering.
func SanitizeText(s string) string {
	// Remove null bytes
	s = strings.ReplaceAll(s, "\x00", "")
	// Replace tabs with spaces
	s = strings.ReplaceAll(s, "\t", "    ")
	// Normalize line endings
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}

// FormatBytes formats a byte count as a human-readable string.
func FormatBytes(bytes int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
