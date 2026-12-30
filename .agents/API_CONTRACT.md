# PressDesk — API Contract Guidelines

Edit api/*.tsp only. Run pnpm build in api to emit OpenAPI 3.1 under tsp-output.

## Base

- Prefix: `/api/v1`
- Content type: `application/json`
- IDs: UUID strings
- Timestamps: RFC 3339 UTC
- Money: integer minor units plus ISO currency code, or a documented decimal-string representation. Never JSON floating-point money.
- Collections: consistent cursor pagination with `items` and `nextCursor`.
- JSON write bodies are limited to 32 KiB, except order creation/update (`POST /orders`, `PUT /orders/{id}`) and layout saves (`PUT /issues/{id}/layout`), which accept up to 4 MiB. Attachment uploads use the configured upload limit (default 20 MiB). Bodies above the limit are rejected with `VALIDATION_ERROR`.
- Unsupported HTTP methods return `405` with `METHOD_NOT_ALLOWED` and an `Allow` header listing supported methods.

## Error envelope

Use a stable structure:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The request contains invalid fields.",
    "details": [
      { "field": "publicationId", "code": "REQUIRED", "message": "Publication is required." }
    ],
    "requestId": "..."
  }
}
```

Do not expose stack traces, SQL details, local paths or internal secrets.

## Resource groups

The implemented API is the subset documented in the sections below. Additional groups such as `/advertisements`, `/ad-publications`, `/refunds`, `/reports/*`, `/media` and separate issue/order item subresources are planned and are not served yet.

## Mutation guidelines

- Create/update requests must not accept calculated totals as authoritative.
- The server resolves tariffs and snapshots them.
- The server verifies that selected issue, publication and block type belong together.
- Payment and allocation writes happen in one transaction.
- Layout updates include an expected version/ETag.
- Status changes use explicit transition endpoints or commands.
- Destructive operations on financial/history entities are prohibited.
- Upload endpoints enforce authentication, authorization, content size and type.

## Implemented administration API

Run pnpm build in api to compile modular TypeSpec and regenerate frontend types.
Cookie pressdesk is HttpOnly, SameSite Strict, expires after eight hours and
requires HTTPS outside development. Send X-PressDesk: 1 and JSON for writes.
POST /auth/setup requires a matching server token of at least 32 characters
and an empty installation. POST /auth/login establishes a session.
POST /auth/password revokes all sessions. POST /auth/logout accepts {}.
Six invalid passwords for an active account block sign-in for one minute.

Use GET collections with q and cursor (30 records per page, empty nextCursor
at the end). Users and publications support state=active or inactive.
PUT replaces the editable fields and requires the version from the list.
An omitted or empty password on a user update preserves the existing hash.
Creation requires a password of 12 or more characters, at most 256 UTF-8 bytes.
A stale version or duplicate name/email returns 409 CONFLICT. Losing the last
active administrator returns 409 LAST_ADMIN. Archive via active=false.
A role manager without user management may only edit roles within their own
permissions. A user manager without role management can only assign or modify
accounts within their own permissions.

## Issues

The canonical source is api/issues.tsp. GET and PUT on
/publications/{publicationId}/schedules operate on one rule. Version 0
is the initial unsaved manual rule. Use ISO dates, weekdays 1 (Monday)
through 7, day 1–31, empty end for open-ended schedules and HH:mm clocks.
Days are local calendar offsets before release, from zero to 365.
POST to the schedules/generate subresource with the saved version and a
closed interval of up to 366 days. Set preview=true first for a dry run.
Creation rechecks occupied dates in a serialized transaction.

GET /issues takes publicationId, from and to with optional status, basis and
cursor. The page size is 31 releases, ordered by local release date. Pass
nextCursor unchanged. The deadline basis matches any local cutoff in the
interval. A release can therefore appear outside its issue month.
POST /issues takes version 0. Number 0 selects the next publication number.
PUT /issues/{id} requires the current version and unchanged publicationId.
Use local minute strings for input and UTC instants for output.
GET /issues/{id} returns the issue, allowed workflow transitions, editability
and chronological status history. POST /issues/{id}/status requires a version,
target status and reason (nonblank for cancellation). Invalid transitions
return 400. Version, date and number conflicts return 409. Disabled
publications reject writes. See ADR-011 for permissions and transition rules.

## Customer and catalogue APIs

The canonical models and routes live in api/customers.tsp and api/catalog.tsp.
All list endpoints return up to 30 rows. Pass nextCursor unchanged with the
same filters. Writes use version 0 for creation and the latest entity version
for changes. Stale versions and duplicate block codes return 409.

The customer directory is global. customers.read or customers.manage permits
reading, customers.manage permits saving. GET /customers accepts q, kind and
state. Use active=false to archive. For POST and PUT, a successful HTTP response
with customer=null and duplicates indicates a warning without a write. Show
the candidates and resubmit with acknowledge=true after explicit confirmation.
This never merges customers. Phone matching compares up to the last ten digits.

The publication catalogue is under /publications/{publicationId}/block-types.
catalog.read, blocks.manage or tariffs.manage grants read access. Block writes
require blocks.manage. An optional initial price also requires tariffs.manage.
GET accepts date (local YYYY-MM-DD, default today), q, state and available.
The selected and next tariffs are independent of the block availability flag.
The block date range is inclusive. Empty end means no upper bound.

POST /publications/{publicationId}/block-types/{id}/tariffs requires
tariffs.manage and the current block version. Every new tariff increments
that version. Send the publication currency and a positive decimal string with
a dot separator. Storage uses signed 64-bit minor units with ISO precision.
Errors PRICE_INVALID, BACKDATED_PRICE and BLOCK_SIZE_INVALID return 400.
Use GET on the same path for history ordered by revision descending, optionally
filtered by currency. Superseded revisions retain the old amount. For other
revisions through is the inclusive date preceding the next price or null.
All timestamps are UTC. No destructive edit or delete endpoint exists.

## Orders and advertisements

The contract is defined in `api/orders.tsp`; generated OpenAPI stays in the
ignored TypeSpec output directory. `GET /orders` supports `q`, `cursor`,
`customerId` and `status`. `GET /orders/{id}` returns the order and allowed
next order statuses. `POST /orders` creates a draft with one or more paid or
free advertisements. Operators provide the customer, block and explicit
issue IDs; the server validates publication ownership, issue intake status,
block availability and the effective tariff for every selected issue. Free
advertisements require a reason and each appearance is priced at zero.

Every appearance stores its block and tariff result in integer minor units
with the currency scale. Order totals are calculated from those snapshots;
client totals are never accepted. Draft edits preserve the price of unchanged
appearances and price new or changed selections transactionally. Confirmed and
later orders cannot be edited. Order status
changes use `POST /orders/{id}/status`; cancellation requires a reason.
Appearance status changes use
`POST /orders/{id}/appearances/{appearanceId}/status`. The allowed lifecycle
is planned, prepared, placed, proofed and published; cancellation is allowed
before publication and needs a reason. Publication can only be confirmed after
the corresponding issue is published. Cancelling an order cancels remaining
appearances with the same reason; published appearances prevent cancellation.
Both workflows have append-only status history and audit events. Payment state
remains independent.

Draft advertisement files upload as `application/octet-stream` to
`POST /orders/{id}/ads/{adId}/attachments?filename=...`. Only JPEG, PNG,
WebP and PDF content up to 20 MiB is accepted; the server detects content type,
generates the disk key, computes SHA-256 and stores metadata in PostgreSQL.
`GET` on the same collection lists attachments. Download through the returned
authorized URL; files are never served from the storage directory as static
assets. Attachments are immutable and may be added while the order is a draft.
Set `PRESSDESK_DATA_DIR` to an absolute, persistent directory; by default the
application uses the operating system user configuration directory.

## Simulated payments

The canonical contract is `api/payments.tsp`. All amounts in responses are
integer minor units encoded as strings, with the currency scale alongside.
Inputs are positive decimal strings using a dot. The server rejects excess
precision and never rounds.

`GET /payments` accepts orderId, customerId and cursor. `GET /payments/orders`
accepts q and cursor. It lists orders eligible for receipts. Use
`GET /payments/orders/{id}` to resolve a linked order and its eligibility.
`GET /payments/orders/{id}/targets?currency=RUB` with its nextCursor to list
allocation targets. The targets endpoint also accepts q. Payment events include
a human-readable targetLabel where applicable. Order and customer balances are available at
`/orders/{id}/payment-balance` and `/customers/{id}/payment-balances`.
Balances exclude cancelled orders and appearances. Outstanding is the total
less net receipts, including unallocated receipts.

`POST /payments` records a simulated receipt with a UUID requestId, orderId,
currency, amount and method. Draft and cancelled orders cannot receive funds.
The currency must be a valid uppercase ISO code other than XXX. The net received
amount cannot exceed the active order total in that currency; a currency with no
active order total is treated as zero. Ineligible orders return
PAYMENT_ORDER_INELIGIBLE and excess receipts return
PAYMENT_EXCEEDS_BALANCE, both with HTTP 409. Invalid currency codes return HTTP
400 VALIDATION_ERROR.
`POST /payments/{id}/events` accepts allocate, release, refund or reverse.
Allocation requires a target of order, ad or appearance and its ID. Release
references the allocation event ID in targetId. Refund and reverse require a
reason and empty target fields. Release requires a reason. Refunds use only
unallocated funds. A reversal requires the full original amount and no prior
refunds or active allocations. Retrying the same command with the same
requestId and actor is safe. Reusing the ID for different data returns 409.

Payment operations return HTTP 409 with PAYMENT_EXCEEDS_AVAILABLE when the
receipt has insufficient available funds, PAYMENT_TARGET_EXCEEDED when the
target has insufficient unallocated value, PAYMENT_RELEASE_EXCEEDED when a
release exceeds its allocation, and PAYMENT_REVERSAL_UNAVAILABLE when a
reversal cannot be performed.

Access requires payments.read or payments.manage. Writes require
payments.manage. Orders and appearances cannot be cancelled while the order
has net receipts. Release allocations and refund or reverse the receipts first.
The simulation makes no external payment calls and stores no card details.

Cancellation returns HTTP 409 with ORDER_HAS_PAYMENTS when net receipts remain
on the order, or ORDER_HAS_PUBLISHED when an order contains published placements.
The client must refresh the order after resolving the conflict.

OrderIssue.issuePublished indicates whether the issue reached the published
status, including after archival. An issue archived after cancellation remains
unpublished. OrderCard.currencyTotals excludes cancelled and moved appearances.
Individual appearances retain their original price snapshots.

Order create and update responses include `inputAdIds` in the same order as
the submitted advertisements. The browser uses these IDs to upload staged
attachments after saving the draft. Upload failures can be retried against the
saved order.

Issue details include `printReadiness` with the number of pending and
unconfirmed placements. Approval, export status and publication transitions
return HTTP 409 with `ISSUE_NOT_PRINT_READY` while active placements lack
confirmation or proofing. Layout approval also requires a saved, valid layout.

Read and save versions through `GET/PUT /issues/{id}/layout`. The save
request includes the current version and a schema-versioned document.
An approved layout revision returns the issue to proofing. Create or repeat
an export through `POST /issues/{id}/exports` with the saved version.
Successful rendering stores a PDF and advances an approved issue to exported.
Download through the authorized URL in the export record. Direct status
changes to exported are rejected. Layout errors return `LAYOUT_NOT_READY`
and an unavailable Chromium renderer returns `RENDERER_UNAVAILABLE`.

## Interface languages

English is the default. Russian is available as the second language. The
language selector on the sign-in and workspace screens saves the explicit
choice (`en` or `ru`) in browser storage and reloads the interface; absent or
unrecognized values resolve to English. Translations cover application labels
and messages. User-entered content remains unchanged. Dates and monetary
display follow the selected language.

Fresh installations seed English default role names: Administrator, Operator,
Editor and Viewer. Migration 014 renames unchanged Russian seed names on
existing installations.

### Intake and layout revisions

OrderDetail.attachments maps ad IDs to arrays of AdAttachment metadata in the same read snapshot as the order. Missing entries mean no files. The individual attachment routes remain available.

The following conflicts use HTTP 409. See api/main.tsp for the error union.

- INTAKE_CLOSED rejects a selection, submission or confirmation outside active intake. The server checks the database clock with a strict cutoff.
- TARIFF_MISSING and BLOCK_UNAVAILABLE distinguish pricing from availability.
- ISSUE_HAS_BOOKINGS prevents cancellation or date changes. LAYOUT_PAGES_LOCKED protects saved page counts.
- ORDER_UNCONFIRMED prevents production. FRAME_MISSING requires a saved frame with matching dimensions before placement and proof. ORDER_UNFINISHED prevents completion with outstanding appearances or no active placements.

A revision can move an exported issue back to proofing. Consumers must reload appearance versions after editing a layout. Appearance history records any automatic rollback.

POST /orders accepts an optional UUID requestId. Reuse it for retries of the same form by the same actor. A repeated request returns the initial draft and inputAdIds if the order is unchanged. Changed input, actor or order version returns HTTP 409 ORDER_REQUEST_CHANGED. Omit the field for PUT. Clients that omit it on creation do not receive replay protection.

## Production workspace

GET reports/month returns issue deadlines, pending material counts and, for readers with both sales and payment access, issue costs and outstanding whole-order balances. PUT issues/{id}/cost requires production and order visibility, payments.manage, minor units and the current cost version. A missing cost differs from zero.

Issue managers can GET issues/{id}/layout/history and its /{version} snapshot. GET and PUT issues/{id}/layout/draft address the signed-in user's draft. Writes check base layout and draft revision. Omit the document to discard. Drafts never authorize production export. Pending confirmed bookings block approval until materials are ready.

Layout saves can specify draftRevision. A mismatch rejects the transaction. Omitting it leaves private drafts intact. Cancellation releases frames in a new shared version within the order transaction.
