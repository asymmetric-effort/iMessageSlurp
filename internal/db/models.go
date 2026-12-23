package db

import "time"

// CoreDataEpoch is the number of seconds between the Unix epoch (1970-01-01)
// and the Core Data epoch (2001-01-01) used by macOS/iOS.
const CoreDataEpoch int64 = 978307200

// CoreDataToTime converts a Core Data timestamp (nanoseconds since 2001-01-01)
// to a Go time.Time in UTC.
func CoreDataToTime(nanosecondsSince2001 int64) time.Time {
	if nanosecondsSince2001 == 0 {
		return time.Time{}
	}
	unixSeconds := nanosecondsSince2001/1_000_000_000 + CoreDataEpoch
	remainderNanos := nanosecondsSince2001 % 1_000_000_000
	return time.Unix(unixSeconds, remainderNanos).UTC()
}

// Handle represents a contact (phone number or email) in the iMessage database.
type Handle struct {
	RowID   int64
	ID      string // phone number or email, e.g. "+15551234567"
	Service string // "iMessage" or "SMS"
}

// Message represents a single message in the iMessage database.
type Message struct {
	RowID                 int64
	GUID                  string
	Text                  *string
	HandleID              int64
	Service               string
	Date                  int64 // nanoseconds since 2001-01-01
	DateRead              int64
	DateDelivered         int64
	IsFromMe              int
	CacheHasAttachments   int
	AssociatedMessageGUID *string
	AttributedBody        []byte // NSAttributedString typedstream blob
}

// DisplayText returns the message text, falling back to extracting
// plain text from the attributedBody blob if text is NULL.
func (m *Message) DisplayText() *string {
	if m.Text != nil {
		return m.Text
	}
	if len(m.AttributedBody) > 0 {
		extracted := ExtractTextFromAttributedBody(m.AttributedBody)
		if extracted != "" {
			return &extracted
		}
	}
	return nil
}

// Chat represents an iMessage conversation.
type Chat struct {
	RowID          int64
	GUID           string
	ChatIdentifier string
	DisplayName    *string
}

// Attachment represents a file attachment in the iMessage database.
type Attachment struct {
	RowID        int64
	GUID         string
	Filename     *string
	MIMEType     *string
	TransferName *string
	TotalBytes   int64
	CreatedDate  int64
}

// ExportMessage is a denormalized message with resolved sender and attachments.
type ExportMessage struct {
	Message
	SenderIdentifier string
	Attachments      []Attachment
}
