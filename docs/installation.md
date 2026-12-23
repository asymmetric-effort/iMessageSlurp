# Installation

## Requirements

- **macOS** (Apple Silicon / arm64)
- **Full Disk Access** — grant in System Settings > Privacy & Security > Full Disk Access
- **Go 1.27.5** (for building from source)

## Build from source

```bash
git clone https://github.com/asymmetric-effort/iMessageSlurp.git
cd iMessageSlurp
make build
```

The binary is built to `build/darwin,arm64/iMessageSlurp`.

## Verify installation

```bash
./build/darwin,arm64/iMessageSlurp version
```

Expected output:

```text
iMessageSlurp v0.0.1 (commit <hash>)
```

## Full Disk Access

iMessageSlurp reads the iMessage database at `~/Library/Messages/chat.db`.
On macOS, this requires Full Disk Access permission:

1. Open **System Settings** > **Privacy & Security** > **Full Disk Access**
2. Click the **+** button
3. Navigate to the iMessageSlurp binary and add it
4. Toggle the switch to enable access

Without this permission, iMessageSlurp will display an error:

```text
permission denied for ~/Library/Messages/chat.db
(grant Full Disk Access in System Settings > Privacy & Security > Full Disk Access)
```
