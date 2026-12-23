package db

import (
	"bytes"
	"unicode/utf8"
)

// ExtractTextFromAttributedBody extracts plain text from an
// NSAttributedString typedstream blob stored in the attributedBody
// column of the iMessage database.
//
// The typedstream format stores an NSAttributedString with:
//   - A "streamtyped" header
//   - Type descriptors and class names
//   - The plain text as a length-prefixed UTF-8 string
//   - Attribute runs (styling, links, mentions)
//
// This function extracts just the plain text content.
func ExtractTextFromAttributedBody(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	// Strategy 1: Find text between NSString and NSDictionary markers.
	// The text content sits between these class descriptors in the
	// typedstream serialization.
	if text := extractBetweenMarkers(data); text != "" {
		return text
	}

	// Strategy 2: Find the longest run of valid UTF-8 text in the blob.
	// This is a fallback for unusual typedstream layouts.
	return extractLongestUTF8Run(data)
}

// extractBetweenMarkers finds text between NSString and NSDictionary
// class markers in the typedstream blob.
func extractBetweenMarkers(data []byte) string {
	// Look for common class name markers in the typedstream
	markers := [][]byte{
		[]byte("NSString"),
		[]byte("NSMutableString"),
		[]byte("NSAttributedString"),
	}

	var bestStart int
	found := false
	for _, marker := range markers {
		idx := bytes.Index(data, marker)
		if idx != -1 {
			candidate := idx + len(marker)
			if !found || candidate > bestStart {
				bestStart = candidate
				found = true
			}
		}
	}

	if !found {
		return ""
	}

	// Find the end: NSDictionary marks the start of attribute data
	endMarkers := [][]byte{
		[]byte("NSDictionary"),
		[]byte("NSMutableDictionary"),
		[]byte{0x86}, // typedstream type marker for attribute runs
	}

	region := data[bestStart:]
	endIdx := len(region)
	for _, marker := range endMarkers {
		idx := bytes.Index(region, marker)
		if idx > 0 && idx < endIdx {
			endIdx = idx
		}
	}

	region = region[:endIdx]

	// The text is preceded by length-encoding bytes.
	// Skip leading non-printable bytes to find the start of text.
	return extractUTF8FromRegion(region)
}

// extractUTF8FromRegion finds the longest valid UTF-8 text run in a
// byte region, skipping leading control/length bytes.
func extractUTF8FromRegion(data []byte) string {
	var best string
	var current bytes.Buffer

	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])
		if r == utf8.RuneError && size <= 1 {
			// Invalid UTF-8 — flush current run
			if current.Len() > len(best) {
				best = current.String()
			}
			current.Reset()
			i++
			continue
		}

		// Accept printable characters, newlines, tabs
		if isPrintableOrWhitespace(r) {
			current.WriteRune(r)
		} else {
			if current.Len() > len(best) {
				best = current.String()
			}
			current.Reset()
		}
		i += size
	}

	if current.Len() > len(best) {
		best = current.String()
	}

	return best
}

// extractLongestUTF8Run scans the entire blob for the longest
// contiguous run of printable UTF-8 text.
func extractLongestUTF8Run(data []byte) string {
	return extractUTF8FromRegion(data)
}

func isPrintableOrWhitespace(r rune) bool {
	if r == '\n' || r == '\r' || r == '\t' || r == ' ' {
		return true
	}
	// Accept standard printable Unicode (letters, digits, punctuation, symbols)
	// Reject control characters (< 0x20) except whitespace above
	return r >= 0x20 && r != 0x7F // DEL
}
