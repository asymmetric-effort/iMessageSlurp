package db

import (
	"testing"
	"time"
)

func TestCoreDataToTime(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  time.Time
	}{
		{
			name:  "zero returns zero time",
			input: 0,
			want:  time.Time{},
		},
		{
			name:  "epoch 2001-01-01 00:00:00 UTC",
			input: 1, // 1 nanosecond after epoch
			want:  time.Date(2001, 1, 1, 0, 0, 0, 1, time.UTC),
		},
		{
			name:  "one second after epoch",
			input: 1_000_000_000,
			want:  time.Date(2001, 1, 1, 0, 0, 1, 0, time.UTC),
		},
		{
			name: "known date 2023-06-15 12:30:00 UTC",
			// 2023-06-15 12:30:00 UTC = Unix 1686832200
			// CoreData seconds = 1686832200 - 978307200 = 708525000
			input: 708525000_000_000_000,
			want:  time.Date(2023, 6, 15, 12, 30, 0, 0, time.UTC),
		},
		{
			name:  "test fixture timestamp",
			input: 700000000000000000,
			// 700000000 seconds since 2001 + 978307200 = 1678307200 unix
			want: time.Unix(700000000+CoreDataEpoch, 0).UTC(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CoreDataToTime(tt.input)
			if !got.Equal(tt.want) {
				t.Errorf("CoreDataToTime(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestCoreDataToTime_Roundtrip(t *testing.T) {
	// Verify that converting a known Unix time to CoreData and back is consistent
	original := time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)
	coreDataSeconds := original.Unix() - CoreDataEpoch
	coreDataNanos := coreDataSeconds * 1_000_000_000

	result := CoreDataToTime(coreDataNanos)
	if !result.Equal(original) {
		t.Errorf("roundtrip failed: got %v, want %v", result, original)
	}
}
