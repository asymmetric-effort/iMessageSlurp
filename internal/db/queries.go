package db

import (
	"fmt"
	"strings"
)

// ListHandles returns all handles (contacts) in the database.
func (r *SQLiteReader) ListHandles() ([]Handle, error) {
	rows, err := r.db.Query(`SELECT ROWID, id, service FROM handle ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query handles: %w", err)
	}
	defer rows.Close()

	var handles []Handle
	for rows.Next() {
		var h Handle
		if err := rows.Scan(&h.RowID, &h.ID, &h.Service); err != nil {
			return nil, fmt.Errorf("scan handle: %w", err)
		}
		handles = append(handles, h)
	}
	return handles, rows.Err()
}

// GetHandleByID looks up a handle by its identifier (phone number or email).
// NormalizePhoneNumber strips formatting characters (spaces, parens, dashes)
// from a phone number, leaving only digits and a leading +.
func NormalizePhoneNumber(input string) string {
	var b strings.Builder
	for _, r := range input {
		if r == '+' || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (r *SQLiteReader) GetHandleByID(identifier string) (*Handle, error) {
	// Try exact match first
	h, err := r.getHandleExact(identifier)
	if err == nil {
		return h, nil
	}

	// If identifier looks like a phone number, try normalized form
	normalized := NormalizePhoneNumber(identifier)
	if normalized != identifier && normalized != "" {
		h, err = r.getHandleExact(normalized)
		if err == nil {
			return h, nil
		}
	}

	return nil, fmt.Errorf("no contact found with identifier %q (also tried %q)", identifier, normalized)
}

func (r *SQLiteReader) getHandleExact(identifier string) (*Handle, error) {
	var h Handle
	err := r.db.QueryRow(
		`SELECT ROWID, id, service FROM handle WHERE id = ?`,
		identifier,
	).Scan(&h.RowID, &h.ID, &h.Service)
	if err != nil {
		return nil, err
	}
	return &h, nil
}

// GetMessagesForHandle returns all messages for a given handle, ordered by date,
// with attachments resolved for each message.
func (r *SQLiteReader) GetMessagesForHandle(handleRowID int64) ([]ExportMessage, error) {
	rows, err := r.db.Query(`
		SELECT m.ROWID, m.guid, m.text, m.handle_id, m.service,
		       m.date, m.date_read, m.date_delivered, m.is_from_me,
		       m.cache_has_attachments, m.associated_message_guid,
		       m.attributedBody
		FROM message m
		WHERE m.handle_id = ?
		ORDER BY m.date ASC
	`, handleRowID)
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}
	defer rows.Close()

	var messages []ExportMessage
	for rows.Next() {
		var msg ExportMessage
		if err := rows.Scan(
			&msg.RowID, &msg.GUID, &msg.Text, &msg.HandleID, &msg.Service,
			&msg.Date, &msg.DateRead, &msg.DateDelivered, &msg.IsFromMe,
			&msg.CacheHasAttachments, &msg.AssociatedMessageGUID,
			&msg.AttributedBody,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range messages {
		if messages[i].IsFromMe == 1 {
			messages[i].SenderIdentifier = "Me"
		} else {
			sender, err := r.resolveHandleID(messages[i].HandleID)
			if err != nil {
				messages[i].SenderIdentifier = fmt.Sprintf("handle:%d", messages[i].HandleID)
			} else {
				messages[i].SenderIdentifier = sender
			}
		}

		if messages[i].CacheHasAttachments == 1 {
			attachments, err := r.getAttachmentsForMessage(messages[i].RowID)
			if err != nil {
				return nil, fmt.Errorf("get attachments for message %d: %w", messages[i].RowID, err)
			}
			messages[i].Attachments = attachments
		}
	}

	return messages, nil
}

// GetAllChats returns all chat records.
func (r *SQLiteReader) GetAllChats() ([]Chat, error) {
	rows, err := r.db.Query(`SELECT ROWID, guid, chat_identifier, display_name FROM chat ORDER BY ROWID`)
	if err != nil {
		return nil, fmt.Errorf("query chats: %w", err)
	}
	defer rows.Close()

	var chats []Chat
	for rows.Next() {
		var c Chat
		if err := rows.Scan(&c.RowID, &c.GUID, &c.ChatIdentifier, &c.DisplayName); err != nil {
			return nil, fmt.Errorf("scan chat: %w", err)
		}
		chats = append(chats, c)
	}
	return chats, rows.Err()
}

func (r *SQLiteReader) resolveHandleID(handleID int64) (string, error) {
	var id string
	err := r.db.QueryRow(`SELECT id FROM handle WHERE ROWID = ?`, handleID).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *SQLiteReader) getAttachmentsForMessage(messageRowID int64) ([]Attachment, error) {
	rows, err := r.db.Query(`
		SELECT a.ROWID, a.guid, a.filename, a.mime_type, a.transfer_name,
		       a.total_bytes, a.created_date
		FROM attachment a
		JOIN message_attachment_join maj ON a.ROWID = maj.attachment_id
		WHERE maj.message_id = ?
	`, messageRowID)
	if err != nil {
		return nil, fmt.Errorf("query attachments: %w", err)
	}
	defer rows.Close()

	var attachments []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(
			&a.RowID, &a.GUID, &a.Filename, &a.MIMEType, &a.TransferName,
			&a.TotalBytes, &a.CreatedDate,
		); err != nil {
			return nil, fmt.Errorf("scan attachment: %w", err)
		}
		attachments = append(attachments, a)
	}
	return attachments, rows.Err()
}
