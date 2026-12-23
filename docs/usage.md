# Usage

## Export a single contact

```bash
iMessageSlurp export --contact "+15551234567" --output ./export.pdf
```

The `--contact` flag accepts a phone number (with country code) or an email
address, matching the identifier stored in the iMessage database.

## Export all contacts

```bash
iMessageSlurp export --all --output ./exports/
```

This creates one PDF per contact in the output directory. Contacts with no
messages are skipped. Each PDF filename is derived from the contact identifier
(e.g., `+15551234567.pdf`).

## Command reference

### `export`

Export iMessage conversations to forensic PDF files.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--contact` | string | yes* | Phone number or email of the contact to export |
| `--all` | bool | yes* | Export conversations for all contacts |
| `--output` | string | yes | Output file path (`.pdf`) or directory (with `--all`) |
| `--db-path` | string | no | Override default database path (default: `~/Library/Messages/chat.db`) |
| `--verbose` | bool | no | Enable verbose output |

*One of `--contact` or `--all` is required. They are mutually exclusive.

### `version`

Print the version and commit hash.

```bash
iMessageSlurp version
```

### `--version`

Print the version string (Cobra built-in flag).

```bash
iMessageSlurp --version
```

## Examples

Export messages from a phone number:

```bash
iMessageSlurp export --contact "+15551234567" --output ./evidence/john.pdf
```

Export messages from an email address:

```bash
iMessageSlurp export --contact "alice@example.com" --output ./evidence/alice.pdf
```

Export all conversations with verbose progress:

```bash
iMessageSlurp export --all --output ./evidence/ --verbose
```

Use a custom database path (for testing or backup databases):

```bash
iMessageSlurp export --contact "+15551234567" \
  --db-path /path/to/backup/chat.db \
  --output ./export.pdf
```
