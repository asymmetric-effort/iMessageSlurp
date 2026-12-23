package db

import (
	"testing"
)

func TestExtractTextFromAttributedBody_Empty(t *testing.T) {
	if got := ExtractTextFromAttributedBody(nil); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
	if got := ExtractTextFromAttributedBody([]byte{}); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestExtractTextFromAttributedBody_WithNSStringMarker(t *testing.T) {
	// Simulate a typedstream blob with NSString marker followed by text
	blob := []byte{
		0x04, 0x0B, // header
	}
	blob = append(blob, []byte("streamtyped")...)
	blob = append(blob, 0x81, 0x83) // type descriptors
	blob = append(blob, []byte("NSString")...)
	blob = append(blob, 0x01, 0x05) // length encoding
	blob = append(blob, []byte("Hello from iMessage!")...)
	blob = append(blob, []byte("NSDictionary")...) // attribute marker
	blob = append(blob, 0x00, 0x00)                // trailing

	got := ExtractTextFromAttributedBody(blob)
	if got != "Hello from iMessage!" {
		t.Errorf("expected 'Hello from iMessage!', got %q", got)
	}
}

func TestExtractTextFromAttributedBody_WithNSMutableString(t *testing.T) {
	blob := []byte("sometypedataNSMutableString")
	blob = append(blob, 0x01, 0x03)
	blob = append(blob, []byte("Test message content here")...)
	blob = append(blob, []byte("NSDictionary")...)

	got := ExtractTextFromAttributedBody(blob)
	if got != "Test message content here" {
		t.Errorf("expected 'Test message content here', got %q", got)
	}
}

func TestExtractTextFromAttributedBody_FallbackToLongestRun(t *testing.T) {
	// No NSString marker — should fall back to longest UTF-8 run
	blob := []byte{0x00, 0x01, 0x02}
	blob = append(blob, []byte("This is the message text")...)
	blob = append(blob, 0x00, 0x01, 0x02)

	got := ExtractTextFromAttributedBody(blob)
	if got != "This is the message text" {
		t.Errorf("expected 'This is the message text', got %q", got)
	}
}

func TestExtractTextFromAttributedBody_Unicode(t *testing.T) {
	blob := []byte("NSString")
	blob = append(blob, 0x01)
	blob = append(blob, []byte("Hello 🎉 World! Café résumé")...)
	blob = append(blob, []byte("NSDictionary")...)

	got := ExtractTextFromAttributedBody(blob)
	if got != "Hello 🎉 World! Café résumé" {
		t.Errorf("expected unicode text, got %q", got)
	}
}

func TestExtractTextFromAttributedBody_MultilineText(t *testing.T) {
	blob := []byte("NSString")
	blob = append(blob, 0x01)
	blob = append(blob, []byte("Line one\nLine two\nLine three")...)
	blob = append(blob, []byte("NSDictionary")...)

	got := ExtractTextFromAttributedBody(blob)
	if got != "Line one\nLine two\nLine three" {
		t.Errorf("expected multiline text, got %q", got)
	}
}

func TestExtractTextFromAttributedBody_OnlyControlBytes(t *testing.T) {
	blob := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05}
	got := ExtractTextFromAttributedBody(blob)
	if got != "" {
		t.Errorf("expected empty for control-only blob, got %q", got)
	}
}

func TestExtractTextFromAttributedBody_EndMarker86(t *testing.T) {
	// 0x86 is a typedstream marker that ends the text section
	blob := []byte("NSString")
	blob = append(blob, 0x01)
	blob = append(blob, []byte("Short text")...)
	blob = append(blob, 0x86) // end marker
	blob = append(blob, []byte("attribute data here")...)

	got := ExtractTextFromAttributedBody(blob)
	if got != "Short text" {
		t.Errorf("expected 'Short text', got %q", got)
	}
}

func TestDisplayText_UsesText(t *testing.T) {
	text := "direct text"
	msg := Message{Text: &text, AttributedBody: []byte("NSStringignored")}
	got := msg.DisplayText()
	if got == nil || *got != "direct text" {
		t.Errorf("DisplayText should prefer Text field, got %v", got)
	}
}

func TestDisplayText_FallsBackToAttributedBody(t *testing.T) {
	blob := []byte("NSString")
	blob = append(blob, 0x01)
	blob = append(blob, []byte("extracted text")...)
	blob = append(blob, []byte("NSDictionary")...)

	msg := Message{Text: nil, AttributedBody: blob}
	got := msg.DisplayText()
	if got == nil || *got != "extracted text" {
		t.Errorf("DisplayText should extract from attributedBody, got %v", got)
	}
}

func TestDisplayText_NilBoth(t *testing.T) {
	msg := Message{Text: nil, AttributedBody: nil}
	got := msg.DisplayText()
	if got != nil {
		t.Errorf("DisplayText should return nil when both are empty, got %v", got)
	}
}

func TestExtractTextFromAttributedBody_InvalidUTF8(t *testing.T) {
	// Blob with invalid UTF-8 sequences mixed with valid text
	blob := []byte("NSString")
	blob = append(blob, 0x01)
	blob = append(blob, []byte("good text")...)
	blob = append(blob, 0xFF, 0xFE) // invalid UTF-8
	blob = append(blob, []byte("more text")...)
	blob = append(blob, []byte("NSDictionary")...)

	got := ExtractTextFromAttributedBody(blob)
	// Should extract the longest valid run
	if got != "more text" && got != "good text" {
		t.Errorf("expected extracted text, got %q", got)
	}
}

func TestExtractTextFromAttributedBody_MixedBinaryAndText(t *testing.T) {
	// Binary garbage with embedded text
	blob := []byte{0x80, 0x81, 0x82, 0xFF, 0xFE}
	blob = append(blob, []byte("The actual message content is here")...)
	blob = append(blob, []byte{0x00, 0x01, 0x80, 0xFF}...)

	got := ExtractTextFromAttributedBody(blob)
	if got != "The actual message content is here" {
		t.Errorf("expected extracted text, got %q", got)
	}
}

func TestExtractUTF8FromRegion_RuneError(t *testing.T) {
	// Data with invalid UTF-8 that triggers RuneError path
	data := []byte{0xFF, 0xFE, 0xFD} // all invalid single bytes
	got := extractUTF8FromRegion(data)
	if got != "" {
		t.Errorf("expected empty for all-invalid bytes, got %q", got)
	}
}

func TestExtractUTF8FromRegion_InvalidThenValid(t *testing.T) {
	data := []byte{0xFF} // invalid byte
	data = append(data, []byte("hello world")...)
	data = append(data, 0xFF) // invalid byte
	got := extractUTF8FromRegion(data)
	if got != "hello world" {
		t.Errorf("expected 'hello world', got %q", got)
	}
}

func TestIsPrintableOrWhitespace(t *testing.T) {
	tests := []struct {
		r    rune
		want bool
	}{
		{'A', true},
		{' ', true},
		{'\n', true},
		{'\t', true},
		{'!', true},
		{'🎉', true},
		{0x00, false},
		{0x01, false},
		{0x7F, false}, // DEL
	}
	for _, tt := range tests {
		got := isPrintableOrWhitespace(tt.r)
		if got != tt.want {
			t.Errorf("isPrintableOrWhitespace(%q) = %v, want %v", tt.r, got, tt.want)
		}
	}
}
