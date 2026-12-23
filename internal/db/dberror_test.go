package db

import (
	"fmt"
	"strings"
	"testing"
)

func TestWrapDBError_FullDiskAccess(t *testing.T) {
	tests := []struct {
		name    string
		errMsg  string
		wantFDA bool
	}{
		{"unable to open", "unable to open database file (14)", true},
		{"not authorized", "not authorized", true},
		{"readonly database", "attempt to write a readonly database", true},
		{"generic error", "some other error", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := wrapDBError("/test/chat.db", fmt.Errorf("%s", tt.errMsg))
			if tt.wantFDA {
				if !strings.Contains(err.Error(), "Full Disk Access") {
					t.Errorf("expected Full Disk Access message, got: %v", err)
				}
			} else {
				if strings.Contains(err.Error(), "Full Disk Access") {
					t.Errorf("unexpected Full Disk Access message for: %s", tt.errMsg)
				}
			}
		})
	}
}

func TestFullDiskAccessError(t *testing.T) {
	err := fullDiskAccessError("/path/to/chat.db")
	msg := err.Error()
	if !strings.Contains(msg, "/path/to/chat.db") {
		t.Error("should contain the path")
	}
	if !strings.Contains(msg, "Full Disk Access") {
		t.Error("should mention Full Disk Access")
	}
	if !strings.Contains(msg, "System Settings") {
		t.Error("should mention System Settings")
	}
}
