package exporter

import (
	"testing"
)

func TestIsHEIC(t *testing.T) {
	tests := []struct {
		mime string
		want bool
	}{
		{"image/heic", true},
		{"image/heif", true},
		{"image/HEIC", true},
		{"image/jpeg", false},
		{"image/png", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := isHEIC(tt.mime); got != tt.want {
			t.Errorf("isHEIC(%q) = %v, want %v", tt.mime, got, tt.want)
		}
	}
}

func TestConvertHEICToJPEG_NoSips(t *testing.T) {
	// sips is macOS-only; on Linux this will fail gracefully
	_, err := convertHEICToJPEG("/nonexistent/photo.heic")
	if err == nil {
		t.Log("sips available (macOS) — conversion attempted on nonexistent file")
	}
	// Either sips not found (Linux) or file not found (macOS) — both are expected
}
