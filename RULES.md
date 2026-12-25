# PressDesk — Non-negotiable Project Rules

These rules apply to every agent, contributor and generated change.

## Product rules

1. One installation can manage one or many publications.
2. Every publication has its own schedule, issue numbering, page format, advertising block catalog, tariffs, timezone and print settings.
3. An order can contain multiple advertisements and may include advertisements for different publications.
4. An advertisement can be scheduled for multiple issues. Each scheduled appearance is a separate publication record.
5. Operators manually choose the issues in which an advertisement should appear. Automatic issue generation must never silently schedule an advertisement.
6. Paid and free advertisements use the same editorial and layout workflow. A free advertisement must have a recorded reason.
7. An operator selects from administrator-configured advertising block types. Do not allow arbitrary block sizes in the ordinary order workflow.
8. Tariff values are snapshotted when an order item/publication is priced. Later tariff changes must not rewrite historical orders.
9. Payments are independent of publication progress. An advertisement may be paid but not laid out, or laid out while payment is outstanding.
10. A PDF export or a placed layout element is not proof that the issue was physically printed or distributed.
11. One payment may be allocated across an order, order items or individual scheduled publications. Support partial payments and multiple payments.
12. Financial history is immutable. Correct mistakes using reversal/refund/adjustment records, not destructive edits.
13. Moving or cancelling a scheduled appearance must preserve its history and reason.
14. Archiving is not deletion.
15. A page may contain advertisements and editorial/static layout elements. The editor must support both.
16. Every issue layout must be reopenable and editable after export.

## Architecture rules

1. Modular monolith only. No microservices.
2. Backend application code is Go. Python is not a second backend and is not required at runtime in the initial version.
3. Frontend is Vue 3 + TypeScript.
4. PostgreSQL is the primary database.
5. Uploaded files are stored directly on the server's local disk. No S3-compatible service, MinIO or external file storage.
6. The layout document is a PressDesk-owned, versioned JSON schema. Never persist only a third-party editor's opaque serialization.
7. The PDF renderer must consume the canonical layout document, not screenshots of the editor.
8. Server-side authorization is mandatory. Hiding a button is not authorization.
9. Use database transactions for financial and workflow operations that change multiple records.
10. Never use floating-point types for currency.
11. Never concatenate untrusted input into SQL, shell commands or filesystem paths.
12. Do not log passwords, session tokens, payment secrets or full sensitive customer data.
13. Do not add dependencies "just in case". Document material dependency choices.

## Filesystem rules

1. Store files under a configurable absolute data directory, for example `/var/lib/pressdesk/data`.
2. Never store uploaded files inside the source repository or frontend public directory.
3. Generate storage names on the server. Original filenames are metadata only.
4. Prevent path traversal and symlink escape. Resolve and validate paths under the configured storage root.
5. Write to a temporary file in the destination filesystem, flush/close, then atomically rename.
6. Stream uploads and downloads. Enforce configurable maximum upload sizes and allowed content types.
7. Store metadata in PostgreSQL: ID, owner/resource, generated key, original name, detected MIME type, size, checksum, created time and status.
8. A database row must not be marked ready until the file is safely persisted.
9. Do not expose the storage directory as a static public directory. Serve downloads through authorized handlers.
10. Backups must cover both PostgreSQL and the local data directory. Document that restoring only one is insufficient.

## Code quality rules

- Go: `gofmt`, `go vet`, table-driven tests where appropriate, context propagation, explicit error handling.
- TypeScript: strict mode, no `any` unless justified and isolated.
- Vue: Composition API and `<script setup lang="ts">`.
- Keep UI components focused. Keep business logic out of presentation components.
- Validate at API boundaries and enforce domain invariants in application services.
- Prefer explicit interfaces at architectural boundaries; avoid interface-per-struct boilerplate.
- Use structured logging.
- Return stable, documented API error codes.
- No hard-coded secrets, credentials, production URLs or filesystem locations.
- No "TODO" placeholders in features marked complete.
