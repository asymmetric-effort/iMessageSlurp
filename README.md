# iMessageSlurp

A forensically-sound tool to export macOS iMessage conversations to PDF.

## Purpose

iMessageSlurp connects to the local macOS iMessage SQLite database and exports
conversations to PDF files with full forensic metadata. Each export includes
SHA256 hashes, timestamps, message GUIDs, and a chain-of-custody manifest
suitable for evidentiary use.

## Requirements

- **macOS** (Apple Silicon / arm64)
- **Full Disk Access** granted in System Settings > Privacy & Security
- **Go 1.27.5** (for building from source)

## Installation

```bash
git clone https://github.com/asymmetric-effort/iMessageSlurp.git
cd iMessageSlurp
make build
```

The binary is built to `build/darwin,arm64/iMessageSlurp`.

## Usage

### Export a single contact

```bash
./build/darwin,arm64/iMessageSlurp export \
  --contact "+15551234567" \
  --output ./export.pdf
```

### Export all contacts

```bash
./build/darwin,arm64/iMessageSlurp export \
  --all \
  --output ./exports/
```

### Flags

| Flag | Description |
|------|-------------|
| `--contact` | Phone number or email of the contact to export |
| `--all` | Export conversations for all contacts |
| `--output` | Output file path (.pdf) or directory (with --all) |
| `--db-path` | Override default database path (default: `~/Library/Messages/chat.db`) |
| `--verbose` | Enable verbose output |

### Version

```bash
./build/darwin,arm64/iMessageSlurp version
```

## Forensic Integrity

Each PDF export includes:

- **Cover page**: tool version, export timestamp (UTC), source database SHA256
  hash, message count, and date range
- **Message pages**: every message with timestamp, sender, text content, and
  message GUID for forensic reference
- **Attachment records**: for each attachment, the filename, size, MIME type,
  and SHA256 hash are recorded. JPEG and PNG images are embedded as thumbnails.
  Binary files and unsupported formats (HEIC, etc.) include metadata only.
- **Manifest page**: a full JSON manifest containing the SHA256 hash chain
  from source database through all attachments to the final PDF

The source database is opened in **read-only mode** with journaling disabled
to ensure no modification of the evidence during export.

## Development

### Make targets

```bash
make clean    # Remove build artifacts
make lint     # Run go vet, markdownlint, checkmake
make test     # Run tests with coverage enforcement (>=99%)
make build    # Build for darwin/arm64
make e2e      # Run end-to-end tests
make all      # clean + lint + test + build
```

### Linter setup

```bash
npm install -g markdownlint-cli2
go install github.com/mrtazz/checkmake/cmd/checkmake@latest
```

### Project structure

```
cmd/                     Cobra CLI commands
internal/db/             iMessage database access (read-only SQLite)
internal/exporter/       PDF generation with forensic metadata
internal/forensic/       SHA256 hashing and manifest generation
internal/attachment/     Attachment file reading and cataloging
tests/e2e/               End-to-end tests
testdata/                Test fixtures (chat.db schema)
```

## Known Limitations

- **HEIC images**: metadata is recorded but images are not visually embedded
  (would require CGO image conversion library)
- **Group chats**: current design exports by contact handle (1:1 conversations).
  Group chat support requires a future `--chat` flag
- **attributedBody**: rich text stored in NSAttributedString typedstream format
  is not yet parsed. Messages with styled content show a placeholder
- **Date range filtering**: no `--start-date` / `--end-date` flags yet

## License

MIT License - Copyright (c) 2026 Asymmetric Effort LLC
