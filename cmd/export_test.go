package cmd

import (
	"testing"
)

func TestValidateExportFlags_MutualExclusivity(t *testing.T) {
	tests := []struct {
		name    string
		contact string
		all     bool
		output  string
		wantErr string
	}{
		{
			name:    "neither contact nor all",
			contact: "",
			all:     false,
			output:  "out.pdf",
			wantErr: "either --contact or --all must be specified",
		},
		{
			name:    "both contact and all",
			contact: "+15551234567",
			all:     true,
			output:  "out.pdf",
			wantErr: "--contact and --all are mutually exclusive",
		},
		{
			name:    "all with pdf extension",
			contact: "",
			all:     true,
			output:  "output.pdf",
			wantErr: "--output must be a directory path when using --all",
		},
		{
			name:    "single contact without pdf extension",
			contact: "+15551234567",
			all:     false,
			output:  "./exports/",
			wantErr: "--output must end with .pdf when exporting a single contact",
		},
		{
			name:    "valid single contact",
			contact: "+15551234567",
			all:     false,
			output:  "export.pdf",
			wantErr: "",
		},
		{
			name:    "valid all contacts",
			contact: "",
			all:     true,
			output:  "./exports/",
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set package-level vars directly
			contact = tt.contact
			allFlag = tt.all
			outputPath = tt.output

			err := validateExportFlags(nil, nil)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.wantErr)
				} else if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
			}
		})
	}
}

func TestValidateExportFlags_CaseInsensitivePDF(t *testing.T) {
	contact = "+15551234567"
	allFlag = false
	outputPath = "export.PDF"
	if err := validateExportFlags(nil, nil); err != nil {
		t.Errorf("should accept .PDF extension: %v", err)
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"+15551234567", "+15551234567"},
		{"alice@example.com", "alice@example.com"},
		{"user (home)", "user__home_"},
		{"../evil/path", ".._evil_path"},
		{"normal", "normal"},
	}

	for _, tt := range tests {
		got := sanitizeFilename(tt.input)
		if got != tt.want {
			t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
