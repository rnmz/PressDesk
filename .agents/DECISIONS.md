# PressDesk — Architecture Decision Records

This file records decisions that materially affect the product or architecture. Add new decisions rather than silently changing established assumptions.

## ADR-024 — Saved layouts and Chromium PDF

Store each saved issue layout as an immutable version of a PressDesk-owned JSON document. Resolve advertisement text and selected local image attachments on the server when saving. Use a configured local Chromium executable in an isolated temporary profile to render trusted HTML generated from the saved version. The Chromium command-line interface avoids an additional Go dependency and supports a bounded, single-renderer process. Record the source version, renderer version, checksum and page count with each export. Only a successful export advances the issue to exported. Repeated exports retain separate records. Editing an approved layout returns the issue to proofing. Keep publication confirmation separate. The first renderer produces RGB PDFs and does not provide PDF/X or CMYK certification.

## ADR-022 — Attachments during order entry

Stage selected files in the browser while entering an advertisement. Save the draft first, then upload each file to its corresponding advertisement through the existing authorized attachment endpoint. Return advertisement IDs in input order from order saves so duplicate titles cannot misdirect files. Retain the saved draft and pending files in the editor when an upload fails, allowing the operator to retry without creating another order. Files remain in browser memory until uploaded.

## ADR-023 — Print readiness

Require every active advertisement placement in an issue to be proofed before the issue can be approved for print, marked exported or marked published. Cancelled placements do not block approval. Draft orders with active placements also block approval. Enforce the rule in the issue service inside the transaction, and serialize booking changes against issue transitions. Show the pending placement count in the issue dialog. Export status was manually recorded until ADR-024 made the renderer the only path to exported (see ADR-024).

## ADR-001 — Modular monolith

**Decision:** One Go backend application organized by business modules.

**Reason:** The initial product needs strong transactional consistency across orders, payments, issue scheduling and layout workflows. Microservices would add operational complexity without a demonstrated scaling need.

## ADR-002 — Vue 3 + TypeScript frontend

**Decision:** Vue 3, TypeScript, Vite, Pinia, Vue Router and PrimeVue for business UI.

**Reason:** Productive component architecture, good ecosystem and a clear separation between admin workflows and the custom page editor.

## ADR-003 — PostgreSQL

**Decision:** PostgreSQL is the authoritative database.

**Reason:** Relational integrity and transactions are essential for the financial and publishing domain. PostgreSQL full-text search is sufficient for the initial product.

## ADR-004 — Local disk file storage

**Decision:** Store file contents directly on the server's local filesystem. Store metadata in PostgreSQL.

**Reason:** Explicit product requirement; no S3, MinIO or external object storage.

**Consequences:** Deployment must provide persistent disk space, permissions, backup/restore and capacity monitoring. Database and files must be backed up together.

## ADR-005 — Canonical PressDesk layout schema

**Decision:** Persist a PressDesk-owned, versioned JSON document. The editor UI and PDF renderer are adapters over this document.

**Reason:** Prevent editor-library lock-in and keep editable source reproducible.

## ADR-006 — HTML/CSS editor and Chromium PDF

**Decision:** Render pages as HTML/CSS using physical units and use Chromium for the initial PDF pipeline. Tiptap provides rich-text editing.

**Reason:** Text layout and print CSS map naturally to the browser rendering engine. This provides a practical first release without a separate PDF service.

**Limitation:** Chromium output is not automatically CMYK/PDF-X compliant. Advanced prepress must be validated separately.

## ADR-007 — No Python runtime initially

**Decision:** Go is the only backend runtime in the initial release. Python may be used for one-off scripts or QA tools if needed.

**Reason:** No current feature justifies a second always-running API service.

## ADR-008 — Development startup

Run embedded goose migrations at startup in a dedicated database. Use a PressDesk schema for future business tables. Fail startup on migration errors and check the schema on readiness requests so a lost database connection is distinguishable from a stopped process. Use Russian for the initial interface; ADR-030 changes the default interface language to English.
Pin the database search path to public for goose history. Qualify application tables with pressdesk to avoid shifting the migration history when the role and schema names match.

## ADR-009 — Administration

First use requires a server-configured random setup token and an empty users table. Serialize administrative writes with a transaction advisory lock. Preserve at least one active user with both user and role management. Permissions are global and additive across roles. Use Argon2id and opaque 8-hour cookie sessions with SHA-256 digests in PostgreSQL. Recheck permissions on every request. Require a same-origin JSON client header for writes. Only explicit development mode permits HTTP cookies. Use optimistic versions, reversible archiving and transactional audit events. Publication geometry uses integer millimetres. Logo uploads, recurring schedules, tariffs and renderer-specific configuration belong with the corresponding media, planning and print modules.

Use Vue Router for deep links, Lucide for navigation icons and Playwright for browser tests. Use sqlc for typed session queries and explicit parameterized repository SQL for administration projections.

## ADR-010 — TypeSpec only

User direction supersedes the original YAML location. api/main.tsp imports modular TypeSpec contracts. Generate OpenAPI 3.1 into ignored build output only. CI compiles TypeSpec.

## ADR-011 — Issue planning

Keep one versioned schedule per publication. Weekly rules take one or more ISO weekdays, monthly rules skip unavailable days. Explicit additions and exclusions override recurrence. Calendar dates and input times use the publication zone. Reject nonexistent and ambiguous local minutes. Snapshot the timezone, prefix and page count at creation. Use UTC instants for deadlines and history.

Generate on explicit request for up to 366 local dates after preview, from today onward. No background scheduling or ad bookings. Serialize writes with the existing administration transaction lock. Number from the highest numeric sequence within the publication, with a manual override. Reserve generated source dates after moves and cancellations. Schedule changes affect future generation only.

Publication readers can see issues. Grant issues.manage initially to publication managers. Only planned and intake-stage issues allow edits. Advance one stage per command, require cancellation reasons and separate publication confirmation. Allow archival after cancellation or publication. Export records were manual production milestones until ADR-024 introduced the Chromium renderer (see ADR-024). Page slots are numbered 1 through the saved count until the layout module owns page content.

## ADR-012 — Customer directory and advertising catalogue

Customers are installation-wide. Store normalized search keys in Go to support Cyrillic even under PostgreSQL C collation. Show possible duplicates (including archived records) before saving and require explicit acknowledgement. Audit customer IDs and changed field names without copying addresses, notes or contacts into the audit log. Order, payment and balance projections depend on milestones 4 and 5.

Use separate customer read/write, catalogue read, block management and tariff management permissions. Initially grant all five only to roles with both user and role management. Existing operators receive permissions through the role editor. Block codes are unique within each publication. Use integer millimetres and validate against the printable area. Allow unpriced drafts but exclude them from available inventory. Write an optional initial price in the block transaction.

Tariffs are append-only revisions. The newest revision on the latest applicable local date wins. Correct a scheduled price by issuing another revision for the same date with a reason. No retroactive changes. Each revision preserves the block name, code, size, currency, author and creation instant. Use integer minor units with ISO standard precision from golang.org/x/text/currency. Decimal strings cross the API boundary. Check the publication currency and block version at write time. Do not silently convert prices across currencies. Historical revisions stay visible. A new currency requires a corresponding tariff. Order-level snapshots will be persisted by the order module.

## ADR-013 — Orders and scheduled ad appearances

An order may contain ads from multiple publications. Operators explicitly pass issue IDs for each ad. Store one `ad_issues` appearance per selected issue with that date's effective tariff, currency scale and block snapshot. Calculate totals by summing integer minor units grouped by currency and scale. The API rejects the whole transaction if one issue is invalid. Free ads use the same appearance flow with zero price and an audited required reason. Draft edits may replace draft appearances; after draft, commercial content and price snapshots are immutable.

Keep commercial order status, appearance production status and issue production status as separate state machines. An appearance can be marked published only after its issue is published. Cancellation requires a reason and writes append-only history. The `moved` appearance status is reserved for a future move operation that creates a replacement appearance with a linked audit record.

## ADR-014 — Advertisement attachments and draft edits

Store ad attachments under the configured absolute data directory. Generate opaque keys, detect JPEG, PNG, WebP or PDF content, limit uploads to 20 MiB, hash while streaming to a temporary file and rename before committing metadata. Authorize uploads against the draft order and downloads against order read permissions. Keep file metadata immutable; back up the data directory together with PostgreSQL.

Draft updates retain advertisement IDs and their attachments. Removing an advertisement with attachments is rejected. Preserve prices for unchanged draft appearances; price new or changed selections in the same transaction. Retain the previous order projection in audit history and reject stale versions. Cancelling an order cancels its remaining appearances with the same recorded reason; published appearances prevent cancellation.

## ADR-015 — Simulated payments and interface languages

Use a persistent simulation of payments. Each receipt belongs to one order and one currency. No bank calls, card numbers or payment credentials are involved. Append allocation, release, refund and reversal events and derive balances from them. Serialize financial writes using the existing transaction lock. Require a request identifier for retry safety and a reason for corrections. Orders with receipts cannot return to draft, and cancellation requires returning all received funds first.

Provide Russian and English interface text with a browser preference, originally defaulting to Russian; ADR-030 changes the default to English and keeps Russian as the second language. Translate application labels and errors while retaining user content as entered. Format dates using the selected language and retain publication timezones for planning.

## ADR-016 — Search and payment guidance

Use paginated search for order and customer selection. Resolve payment deep links to a human-readable order summary, including its eligibility. Return distinct payment errors for ineligible orders and amounts exceeding the outstanding balance. Keep explicit issue selection across months and never select issues automatically.

## ADR-017 — Payment operation limits

Expose distinct errors for insufficient available payment funds and exhausted allocation targets. Show the available amount in the operation dialog and validate amounts in minor units. The server remains authoritative when balances change concurrently.

## ADR-018 — Explicit workflow actions

Present order and appearance transitions as named actions with a confirmation explaining their effects. Cancellation requires a reason. Return distinct errors when financial records or published appearances prevent cancellation. Keep production status changes separate from actual layout and printing operations.

## ADR-019 — Archived issues and active order totals

An issue can be archived after publication or cancellation. Preserve the
distinction by deriving publication from its status history. Allow an
appearance to be confirmed after its issue has been archived only if the
issue was published. Show active order totals without cancelled or moved
appearances, matching payment balances. Keep the original appearance prices
in the order history and detail.

## ADR-020 — HTTP hardening and authentication throttling

Apply browser security headers to both the API and the served application.
Restrict scripts and network connections to the application origin, allowing
inline styles for Vue's dynamic presentation. Rate-limit authentication writes
by the direct peer address with a bounded in-memory token bucket. Do not trust
forwarded address headers without a configured trusted proxy. Deploy network
access behind HTTPS and enable HSTS at the TLS terminator.

Use the Go rooted filesystem API for attachment operations so symlinks cannot
escape the configured storage tree. Allow a deployment to lower the upload
limit from the 20 MiB database and API maximum.

## ADR-021 — Minimize order audit data

Keep identifiers, status, versions, tariff snapshots and placement selections
in order audit snapshots. Exclude customer contact details and free-text
advertisement content and notes. The protected order record remains the source
for current content.


## ADR-025 — Intake and production gates

Require active intake and a strictly future deadline at draft save, submission and confirmation. Use the database clock after locking issues. A stale draft remains available for correction or cancellation. A submitted order that missed intake must be cancelled after settling any simulated receipts. Require confirmation before production and publication of all remaining appearances before completion. Block issue cancellation while any active booking remains. Keep earlier PDFs immutable. A revision after export, before publication, returns the issue to proofing and requires fresh approval and export.

## ADR-026 — Production consistency

Do not move a booked issue to a different date or change page count under an existing layout. Expose prepared and subsequent placements in the layout. Require a matching frame in the latest saved version before recording placement or proof. If a checked frame changes page, dimensions, image or coordinates, return it to placed. Removing a placed or checked frame returns it to prepared. Keep transitions in appearance history. Keep page-level approval separate.

Decode PNG and JPEG attachments before committing storage, limiting decoded dimensions to 24 million pixels per image to bound memory. Reject truncated PDF and WebP envelopes. These checks do not certify the contents.

## ADR-027 — Retrying new orders

Use an optional requestId on creation for backwards compatibility. The browser generates one key per new order form. Store a digest of the parsed request and the ordered ad IDs in the creation transaction. Replay only for the same actor, exact input and unchanged draft. Refuse ambiguous retries after changes so files cannot be attached to a different ad.

## ADR-028 — Audit corrections

Active order projections exclude cancelled and moved appearances consistently: `currencyTotals`, `gross` and per-ad totals use the same active filter, while individual appearance snapshots keep their original prices. Advertisement ordering includes the ad ID as a deterministic tie-breaker.

JSON write bodies are capped at 32 KiB by default; order create/update and layout save accept up to 4 MiB to cover documented field limits. Attachment uploads use the configured upload limit. Validation failures from the media store are wrapped in `media.ErrInvalid` and mapped to HTTP 400; filesystem and storage I/O failures remain internal errors and are logged with HTTP 500.

Payment receipts require a valid uppercase ISO currency other than XXX. A currency with no active order total is treated as zero outstanding, so any positive receipt returns `PAYMENT_EXCEEDS_BALANCE` instead of 404. Allocation targets that exist but are inactive or have no active value return `PAYMENT_TARGET_EXCEEDED`.

The Chromium renderer verifies the `data-render-status` attribute on the body element rather than searching all DOM text, so user advertisement content cannot spoof readiness. The API advertises accurate `Allow` headers on 405 responses and includes `405`/`METHOD_NOT_ALLOWED` in the TypeSpec failure contract.

## ADR-029 — Implemented frontend stack

The current interface is built with Vue 3, TypeScript, Vite, Vue Router (hash history), Lucide icons and custom CSS. Pinia, TanStack Query, PrimeVue, Tailwind CSS, vee-validate, Zod and Tiptap are not installed; component-local state, typed `fetch` service modules, native form constraints and plain text boxes are used instead. This supersedes the UI-library selections in ADR-002 and the Tiptap/rich-text portion of ADR-006 until a concrete need justifies adding those dependencies.

## ADR-030 — English-first interface

English is the default interface language. Russian remains available as the second language and is chosen explicitly in the language selector. The browser stores an explicit choice under `pressdesk.locale`; missing or unrecognized values resolve to English, so existing users who previously selected Russian keep it. Dates, monetary formatting, validation messages and help content follow the active locale; user-entered content is never translated.

Fresh installations seed English default role names: Administrator, Operator, Editor and Viewer. Migration 014 renames unchanged Russian seed roles on existing installations while preserving permissions and bumping their optimistic versions.

## ADR-031 — Key-based localization dictionaries

Localization uses two flat key-value dictionaries, `frontend/src/locales/en.json` and `frontend/src/locales/ru.json`, with semantic namespaced keys such as `common.save`, `orders.new_order`, `errors.validation_error` and `help.start.title`. Components call the typed `t("namespace.key")` helper; no source-language sentences are used as keys and no Russian text is embedded in components or TypeScript modules. English and Russian dictionaries must contain identical key sets; `i18n.test.ts` enforces parity. Help content and audit labels are stored in the same dictionaries. Adding a UI string requires adding the key to both files and using it through `t()`.

The helper is intentionally small and dependency-free rather than adopting a full runtime library; it keeps the Vue `t()` call shape while the dictionary files remain compatible with a later migration to vue-i18n if pluralization or interpolation needs justify it.

## ADR-032 - Windows development database port

Probe the loopback port before starting the private cluster. If Windows blocks
the default 55438 or it is occupied, let Windows assign a free port. Honor an
explicit -DatabasePort or fail. Never attach to an unknown listener.

Reserve the HTTP port during database port selection to prevent collisions. Release both probes before building.

## ADR-033 - Monthly production and sales

Use issue date for the reporting month and the first published transition in
the issue timezone for actual release. Count confirmed, in-progress and completed
order appearances, excluding moved and cancelled records. Attribute booked value
to the order creator, never infer receipts. Keep currency and scale separate.
Allocation for an ad spans multiple paid appearances only. Active ad and
appearance allocations for that ad are mutually exclusive until released.

## ADR-034 - Order completion and issue navigation

A confirmed order may close directly once every active placement has been
explicitly marked published. Export alone never completes an order. Issue
filters include associated drafts and historical placements. Order totals
remain for the entire order. Layout placement uses available page space and
keeps manual editing and server preflight authoritative.

## ADR-035 - Print geometry

Treat page dimensions as trim. Chromium paints the outer page including bleed.
Use pdfcpu to parse the local renderer output and explicitly set MediaBox,
CropBox, BleedBox and TrimBox. Only images explicitly set to cover extend
past touching trim edges. Text and other objects retain their trim coordinates.
Optional alignment, weight and image fit are backward compatible with v1.
No automatic CMYK conversion or PDF/X claim is made.

## ADR-036 - Publication designs

Store immutable, publication-scoped design revisions. An unsaved layout starts
with the latest revision. Persist the chosen revision with the layout and keep
legacy layouts unstyled. Page masters are decorative layers independent of
booked placements. PDF import rasterizes a selected page locally. Reject
fonts with restricted, bitmap-only or no-subsetting embedding flags. Limit
design writes to publication managers and exclude binary data from audit.

## ADR-037 — Editable PDF pages

PDF.js extracts text and raster objects from a selected page in the browser.
Remaining artwork becomes a background layer. Designers link objects to booked
placements manually. Local edits belong to the layout version and preserve
the original order materials. Layout JSON is limited to 32 MiB.

## ADR-038 — Repository documentation

Keep the project overview in the root README. Reserve docs/en and docs/ru for user guides, operating instructions and screenshots. Keep specifications, audits, development notes, project rules and planning documents in .agents. Use repository-relative links.

## ADR-039 — Production workspace

Use issue dates and publication time zones for monthly dashboards. Expenses are versioned totals in minor units per issue and currency. Show booked sales separately from payments. Treat confirmed pending materials as reservations, never as proofed placements. Keep private recovery drafts outside shared layout versions. Restoring a version goes through normal layout validation and approval.

## ADR-040 — Reservation lifecycle

Cancel a placement and release its frame in the same transaction. Append an immutable layout version per affected issue and preserve unrelated frames and resolved assets. Reject stale and overlapping ad bookings. A private draft is consumed only when its revision matches the editor's copy.

## ADR-041 — Localized report downloads

CSV and XLSX share filtered report rows and permission checks. Load ExcelJS on demand. Keep mixed currencies and amounts exceeding Excel precision as text.
