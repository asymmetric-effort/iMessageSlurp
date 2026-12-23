package attachment

import "fmt"

// AttachmentNotFoundError indicates an attachment file is missing from disk.
type AttachmentNotFoundError struct {
	Path string
}

func (e *AttachmentNotFoundError) Error() string {
	return fmt.Sprintf("attachment not found: %s", e.Path)
}

// AttachmentPermissionError indicates insufficient permissions to read an attachment.
type AttachmentPermissionError struct {
	Path string
}

func (e *AttachmentPermissionError) Error() string {
	return fmt.Sprintf("permission denied for attachment: %s", e.Path)
}
