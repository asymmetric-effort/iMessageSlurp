package db

import "testing"

func TestNormalizePhoneNumber(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"+1 (940) 654-6624", "+19406546624"},
		{"+15551234567", "+15551234567"},
		{"(555) 123-4567", "5551234567"},
		{"+44 20 7946 0958", "+442079460958"},
		{"555.123.4567", "5551234567"},
		{"", ""},
		{"alice@example.com", ""},
		{"+1-555-123-4567", "+15551234567"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := NormalizePhoneNumber(tt.input)
			if got != tt.want {
				t.Errorf("NormalizePhoneNumber(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetHandleByID_NormalizedLookup(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	// Test fixture has handle "+15551234567"
	// Look up with formatted number
	h, err := reader.GetHandleByID("+1 (555) 123-4567")
	if err != nil {
		t.Fatalf("expected normalized lookup to find handle: %v", err)
	}
	if h.ID != "+15551234567" {
		t.Errorf("ID = %q, want '+15551234567'", h.ID)
	}
}

func TestGetHandleByID_ExactMatch(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	// Email exact match
	h, err := reader.GetHandleByID("alice@example.com")
	if err != nil {
		t.Fatalf("expected exact match: %v", err)
	}
	if h.ID != "alice@example.com" {
		t.Errorf("ID = %q", h.ID)
	}
}

func TestGetHandleByID_NotFound_Normalized(t *testing.T) {
	dbPath := createTestDB(t)
	reader, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	_, err = reader.GetHandleByID("+10000000000")
	if err == nil {
		t.Fatal("expected error for non-existent handle")
	}
}
