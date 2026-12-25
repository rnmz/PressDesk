# PressDesk — Architecture

## 1. System shape

PressDesk is a **modular monolith**.

```text
Browser
  └── Vue 3 + TypeScript
        ├── Business UI
        ├── Page editor
        └── Typed API client
              │ HTTPS / JSON
              ▼
        Go application
        ├── HTTP/API layer
        ├── Authentication + RBAC
        ├── Application services
        ├── Domain rules
        ├── Repositories (sqlc/pgx)
        ├── Local filesystem service
        ├── PDF rendering coordinator
        └── Synchronous job coordination (persistent worker planned)
              │
       ┌──────┴────────┐
       ▼               ▼
  PostgreSQL       Local disk
       ▲
       │
  Chromium (PDF render worker controlled by Go)
```

The Go process owns business logic, API, authorization, file access and job coordination. PostgreSQL owns structured records. Local disk owns binary file contents. Chromium is a rendering dependency, not a separate business service.

## 2. Backend layers

### Transport
HTTP routes, request/response DTOs, middleware, authentication extraction and error mapping. Keep handlers thin.

### Application
Use-case orchestration and transaction boundaries. Examples:

- CreateOrder
- AddAdvertisementToOrder
- ScheduleAdvertisement
- RecordPayment
- AllocatePayment
- GenerateIssuesFromSchedule
- PlaceAdvertisementInLayout
- ApproveIssue
- ExportIssuePDF
- PublishIssue

### Domain
Business invariants, status transitions, money calculations and value objects. Domain code must not depend on HTTP or Vue.

### Persistence
SQL queries and repositories. Use explicit SQL and generated `sqlc` code. A repository should not hide important transaction semantics.

### Infrastructure
Local filesystem, Chromium process management, email adapter if added later, clock and ID providers.

## 3. Transaction rules

Use database transactions for:

- Creating an order with multiple items.
- Recalculating and snapshotting prices.
- Scheduling or moving advertisements.
- Recording payments and allocations.
- Issuing refunds/reversals.
- Changing issue status with audit history.
- Saving a layout version and its elements.
- Publishing an issue.

A transaction must either commit all related business changes or none. Never make a payment appear successful if its ledger/allocation write failed.

## 4. Layout architecture

The editor has three separate concerns:

1. **Document model** — canonical, versioned PressDesk JSON.
2. **Editor view** — Vue components and interaction state.
3. **Print renderer** — isolated print HTML/CSS generated from the saved document version.

The editor may have transient selection, zoom, hover and drag state. These are not persisted unless they represent an actual document change. The current editor persists the schema documented in `EDITOR_SPEC.md`; rich-text and standalone image extensions are planned.

The print renderer must not depend on editor toolbar components, browser selection state or current unsaved UI state.

## 5. Background work

The current release runs issue generation, PDF exports and other jobs synchronously inside the request transaction boundary; a bounded in-process renderer slot prevents concurrent Chromium runs. For jobs that must survive restart (long PDF exports, issue generation, thumbnail creation), a PostgreSQL-backed job table with idempotent handlers is planned.

Do not introduce Redis or a message broker in the first version.

## 6. Concurrency

Use optimistic concurrency for editable resources:

- Include a version or `updated_at` token in layout/order updates.
- Reject stale updates with HTTP 409 and return enough information for the UI to refresh.
- Avoid last-write-wins for page layouts.

Autosave should debounce changes, serialize writes and display saved/saving/conflict/error states.

## 7. Audit

Audit records are append-only. Capture actor, action, entity type/ID, timestamp, reason, request ID and a safe structured diff. Avoid storing secrets or unnecessary personal data in audit payloads.

## 8. API conventions

- Prefix: `/api/v1`.
- JSON request and response bodies.
- UUID resource IDs.
- ISO-8601 timestamps in UTC.
- Stable machine-readable error codes.
- Pagination: `limit`, `cursor` (or documented page-based pagination consistently).
- Filters are explicit query parameters.
- Mutations validate ownership and permissions.
- OpenAPI is the API source of truth.

## 9. Deployment and trust boundaries

The browser is untrusted. Recalculate totals, validate statuses, check permissions and verify file access in Go.

The local data directory is private. Never expose it with a generic static file server. Use authorized download endpoints and safe content-disposition headers.
