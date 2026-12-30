# PressDesk — Technology Decisions

## 1. Selected stack

| Layer | Choice | Reason |
|---|---|---|
| Backend | Go, latest stable version supported by deployment target | Single compiled service, concurrency, simple operations |
| HTTP router | `chi` | Small, idiomatic, middleware-friendly |
| Database | PostgreSQL | Transactions, constraints, reporting, full-text search |
| PostgreSQL driver | `pgx` | Direct, mature PostgreSQL access |
| SQL generation | `sqlc` | Typed Go code generated from explicit SQL |
| Migrations | `goose` | Versioned SQL migrations |
| Frontend | Vue 3 + TypeScript | Productive component model, strong ecosystem |
| Build tooling | Vite | Fast frontend development/build |
| Package manager | pnpm | Reproducible workspace and lockfile |
| Routing | Vue Router | Standard route management |
| UI state | Vue component state (Pinia planned) | Shared client-side state is currently component-local; Pinia is not yet a dependency |
| Server state | Typed `fetch` service modules (TanStack Query planned) | Caching/invalidation helpers are currently hand-written; TanStack Query is not yet a dependency |
| UI components | Custom Vue components (PrimeVue planned) | The current interface uses focused custom components and CSS; PrimeVue is not yet a dependency |
| CSS | Custom stylesheet (Tailwind planned) | Shared design tokens and component styles live in `src/style.css` and module CSS files |
| Forms/validation | Native HTML constraints + server validation (vee-validate + Zod planned) | The server remains authoritative; client validation libraries are not yet dependencies |
| Page editor | Custom Vue + HTML/CSS page surface | Physical units, DOM layout and precise print rendering |
| Rich text | Plain text boxes (Tiptap planned) | Rich-text formatting is a planned editor extension over the canonical schema |
| Drag/resize | Pointer Events + focused interaction code | Avoid binding the document format to a canvas library |
| PDF rendering | Headless Chromium CLI controlled from Go | Reuse HTML/CSS layout model and render exact-size pages |
| File storage | Local filesystem | Explicit requirement; no object storage |
| API contract | OpenAPI 3.1 | Typed clients, discoverability and contract tests |
| Logging | Go `slog` | Standard structured logging |
| Observability | Structured logs now; OpenTelemetry hooks planned | Optional instrumentation without requiring a monitoring platform |
| Tests | Go `testing`, disposable PostgreSQL; Vitest; Playwright | Unit, integration and browser-level coverage |
| Deployment | Docker Compose for self-hosting | Simple single-server deployment |

Use current stable compatible releases when implementing. Pin exact versions in `go.mod`, `pnpm-lock.yaml` and container image tags. Do not blindly use floating `latest` tags in production.

The frontend dependency list is intentionally small: Vue, Vue Router and Lucide icons. Libraries listed as planned above (Pinia, TanStack Query, PrimeVue, Tailwind, vee-validate, Zod, Tiptap) are not installed and must not be assumed present; adding any of them requires a concrete reason under `RULES.md`. See ADR-029.

## 2. Backend details

Use a modular monolith with packages grouped by business capability:

- auth
- users
- publications
- schedules
- issues
- customers
- orders
- advertisements
- pricing
- payments
- layouts
- media
- reports
- audit

Recommended Go libraries:

- `github.com/go-chi/chi/v5` — HTTP routing.
- `github.com/jackc/pgx/v5` — PostgreSQL.
- `github.com/pressly/goose/v3` — migrations.
- `github.com/google/uuid` — UUIDs, if UUID generation is not handled by PostgreSQL.
- `github.com/shopspring/decimal` — exact decimal arithmetic if currency minor units are not used.
- `golang.org/x/crypto/argon2` — password hashing, or use a reviewed authentication library with a supported password hash.

Prefer integer minor units for money when the currency precision is known and controlled. If multi-currency precision requires it, use a decimal type. Never use floating point.

Do not adopt a large ORM by default. Use SQL migrations and `sqlc`-generated query code. This keeps queries visible and makes reporting and transaction boundaries explicit.

## 3. Frontend details

Use Vue 3 Composition API with `<script setup lang="ts">` and strict TypeScript.

Suggested frontend organization:

- `app/` — bootstrap, router, providers.
- `shared/` — design system, API client, common types.
- `modules/` — customers, orders, publications, issues, payments, reports.
- `editor/` — page workspace, canvas surface, object tools, inspector, history.
- `entities/` — domain-facing UI models where appropriate.

PrimeVue is for ordinary business screens (tables, dialogs, forms, menus). The newspaper editor should have a purpose-built interface rather than being assembled from generic admin widgets.

Use typed API functions generated from OpenAPI where practical. Do not duplicate domain calculations in the browser. The browser may preview totals, but the backend recalculates and validates all prices and balances.

## 4. Why not Fabric.js/Konva as the canonical editor?

PressDesk needs exact physical page dimensions, rich text, accessibility, editable text and deterministic print output. A DOM/CSS page surface maps more naturally to Chromium's print renderer than a canvas bitmap.

Implement the editor as a custom interaction layer over a page rendered in HTML/CSS:

- Page dimensions are stored in millimetres.
- The editor applies a zoom transform for screen display.
- Elements use absolute positioning with physical-unit geometry.
- Tiptap edits rich text inside text frames.
- Pointer interactions update the canonical document model.
- The same document model is rendered in a separate print route with editor controls removed.

Do not make editor-library internal state the persisted document. If an interaction library is later adopted, it must remain an adapter over PressDesk's own layout schema.

## 5. PDF rendering boundaries

The Go service asks a local Chromium process to render a controlled print route from a saved layout version. Use isolated browser contexts, bounded concurrency and timeouts. Do not accept arbitrary user URLs or arbitrary HTML as render targets.

The print route must:

- Load only trusted PressDesk templates and authorized local assets.
- Set `@page` dimensions and margins explicitly.
- Use print CSS and disable browser headers/footers.
- Wait for fonts and images to finish loading.
- Report missing assets/fonts as render errors.
- Save output atomically and record its source layout version.

Chromium PDF is a sensible first implementation for accurate RGB page output. It is not automatically a professional CMYK/PDF-X prepress engine. Treat advanced prepress support as a later, separately tested project.

## 6. Python policy

Do not create a Python API service in the initial architecture. It adds another runtime, deployment path and operational surface without a demonstrated requirement.

Python may be used for:
- One-off migration/import scripts.
- Test data generation and external QA tooling.
- A future isolated document-processing utility only if Go libraries prove inadequate.

Any future Python component must have a narrow CLI or internal API contract, tests and a clear reason. It must not duplicate business logic already implemented in Go.

## 7. Local filesystem storage

Use a configurable root, for example:

- Linux: `/var/lib/pressdesk/data`
- Development: `./.local-data` (gitignored)
- Windows: a configurable application data directory

Recommended layout:

```text
<data-root>/
  media/
    2026/12/<generated-id>
  exports/
    <publication-id>/<issue-id>/<export-id>.pdf
  fonts/
    <generated-id>
  tmp/
```

The exact structure may evolve, but database metadata must refer to opaque generated storage keys, not user-provided paths.

Uploads must be streamed to temporary files, size-limited, content-inspected, checksummed and atomically moved. Downloads go through authenticated handlers. Back up the data directory and database together.

## 8. Deployment

Initial deployment:

- One PressDesk Go process.
- One PostgreSQL instance.
- One local data directory/volume.
- One local Chromium installation.
- Optional reverse proxy for TLS and request limits.

Docker Compose is a deployment convenience, not a requirement for the application architecture. Do not require Kubernetes.
