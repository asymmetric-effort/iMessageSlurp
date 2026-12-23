package exporter

import (
	"testing"
	"time"

	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
)

func TestFormatter_FormatTimestamp(t *testing.T) {
	f := NewFormatterWithTZ(time.UTC)

	tests := []struct {
		name  string
		input int64
		want  string
	}{
		{"zero", 0, "(no timestamp)"},
		{"valid", 708525000_000_000_000, "2023-06-15 12:30:00 UTC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f.FormatTimestamp(tt.input)
			if got != tt.want {
				t.Errorf("FormatTimestamp(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatter_FormatSender(t *testing.T) {
	f := NewFormatter()

	tests := []struct {
		name string
		msg  db.ExportMessage
		want string
	}{
		{
			name: "from me",
			msg:  db.ExportMessage{Message: db.Message{IsFromMe: 1}, SenderIdentifier: "+15551234567"},
			want: "Me",
		},
		{
			name: "from contact",
			msg:  db.ExportMessage{Message: db.Message{IsFromMe: 0}, SenderIdentifier: "+15551234567"},
			want: "+15551234567",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f.FormatSender(tt.msg)
			if got != tt.want {
				t.Errorf("FormatSender() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatter_FormatMessageLine(t *testing.T) {
	f := NewFormatterWithTZ(time.UTC)
	text := "Hello world"
	msg := db.ExportMessage{
		Message: db.Message{
			Date:     708525000_000_000_000,
			IsFromMe: 0,
			Text:     &text,
		},
		SenderIdentifier: "+15551234567",
	}

	got := f.FormatMessageLine(msg)
	want := "[2023-06-15 12:30:00 UTC] +15551234567: Hello world"
	if got != want {
		t.Errorf("FormatMessageLine() = %q, want %q", got, want)
	}
}

func TestFormatter_FormatMessageLine_NilText(t *testing.T) {
	f := NewFormatterWithTZ(time.UTC)
	msg := db.ExportMessage{
		Message: db.Message{
			Date:     708525000_000_000_000,
			IsFromMe: 1,
		},
		SenderIdentifier: "Me",
	}

	got := f.FormatMessageLine(msg)
	want := "[2023-06-15 12:30:00 UTC] Me: (no text)"
	if got != want {
		t.Errorf("FormatMessageLine() = %q, want %q", got, want)
	}
}

func TestFormatter_FormatAttachmentInfo(t *testing.T) {
	f := NewFormatter()
	got := f.FormatAttachmentInfo("photo.jpg", 102400, "abc123")
	want := "[Attachment: photo.jpg, 100.0 KB, SHA256: abc123]"
	if got != want {
		t.Errorf("FormatAttachmentInfo() = %q, want %q", got, want)
	}
}

func TestSanitizeText(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"null bytes", "hello\x00world", "helloworld"},
		{"tabs", "hello\tworld", "hello    world"},
		{"crlf", "hello\r\nworld", "hello\nworld"},
		{"cr only", "hello\rworld", "hello\nworld"},
		{"clean", "hello world", "hello world"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SanitizeText(tt.input)
			if got != tt.want {
				t.Errorf("SanitizeText(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tt := range tests {
		got := FormatBytes(tt.input)
		if got != tt.want {
			t.Errorf("FormatBytes(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestNewFormatter(t *testing.T) {
	f := NewFormatter()
	if f.TimeZone == nil {
		t.Error("TimeZone should not be nil")
	}
}

func TestNewFormatterWithTZ(t *testing.T) {
	tz, _ := time.LoadLocation("America/New_York")
	f := NewFormatterWithTZ(tz)
	if f.TimeZone != tz {
		t.Error("TimeZone mismatch")
	}
}
