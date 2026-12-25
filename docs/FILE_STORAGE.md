# PressDesk — Local Filesystem Storage

## Requirements

All uploaded and generated files are stored on the same server filesystem where PressDesk runs. No object storage service is used.

## Configuration

`PRESSDESK_DATA_DIR` must be an absolute path. Relative paths are rejected at startup. When the variable is unset, the application uses the operating system user configuration directory (`<user config>/PressDesk/data`). Development and production should point it at a persistent directory outside the source tree (for example `%LOCALAPPDATA%\PressDesk\data` on Windows or `/var/lib/pressdesk/data` on Linux).

## File lifecycle

1. Authenticate and authorize the upload request.
2. Enforce request and per-file size limits.
3. Generate an opaque UUID-based storage key on the server.
4. Stream bytes into a temporary file (`.upload-<key>.tmp`) in the storage root.
5. Detect MIME type from content; do not trust the browser's Content-Type or filename extension.
6. Validate allowed file type and optional image dimensions.
7. Calculate SHA-256 checksum while streaming.
8. Flush and close the temporary file.
9. Atomically rename to its final location (`<data-root>/files/<key>`) under the data root.
10. In a database transaction, create/mark the MediaFile record ready. If database persistence fails, remove the orphaned file. A crash between rename and metadata commit can leave an unreferenced file; cleanup is currently manual.
11. Serve files only through authorized download handlers.

## Security

- Never use the original filename as a path.
- Reject path traversal and ensure resolved paths remain inside the data root.
- Do not follow attacker-controlled symlinks.
- Set safe `Content-Disposition` headers.
- Use `X-Content-Type-Options: nosniff`.
- Consider image re-encoding/thumbnails for untrusted raster uploads.
- Do not serve uploaded HTML/SVG as active same-origin content. Sanitize or force download.
- Fonts require explicit administrator upload/approval and license confirmation.
- Keep temporary files private and clean stale temporary uploads.

## Current layout

```text
<data-root>/
  files/
    <32-hex-generated-key>     attachment contents and exported PDFs
    .upload-<key>.tmp          transient upload file (removed after rename/failure)
```

Attachment and export metadata (original name, MIME type, size, SHA-256, owner and creation time) lives in PostgreSQL and refers to opaque generated keys. The exact directory structure may evolve, but database metadata must never contain user-provided paths. Exports are stored under the same generated-key namespace and served through authorized download endpoints.

## Backup and restore

A consistent backup must include:
- PostgreSQL database dump.
- Entire data directory.
- Configuration/secrets stored separately and securely.

Document restore order and verify that MediaFile metadata points to existing files. Run periodic restore tests. A database-only backup is not a complete PressDesk backup.
