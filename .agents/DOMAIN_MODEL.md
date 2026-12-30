# PressDesk — Domain Model

This document defines the main entities and their relationships. Exact table names and normalization may be refined during implementation, but the business distinctions must remain.

## Core entities

### User, Role, Permission
Users authenticate. Roles group permissions. Users may have one or more roles. Permission checks are server-side and may be scoped to publications where necessary.

### Publication
An independently configured newspaper or periodical. Owns schedules, issues, tariffs, block types, timezone, currency and print settings.

### PublicationSchedule
Defines recurring issue dates and intake deadlines. Includes timezone, recurrence, exceptions and active range. Issue generation is idempotent.

### Issue
A specific numbered/date-based edition of a publication. Owns pages, scheduled appearances, layout versions and exports.

### Customer
An individual or organization. Owns orders and contact details.

### Order
Commercial agreement with one customer. Can contain multiple order items, potentially across publications.

### OrderItem
A commercial line within an order. Usually represents an advertisement booking or a related charge. Holds price/discount snapshots and links to the advertisement.

### Advertisement
The reusable content of an ad: headline, body, category, contacts, assets and paid/free classification. It is not itself a specific appearance in an issue.

### AdPublication (scheduled appearance)
One planned appearance of an advertisement in one issue. This is the critical separation between content and placement. It holds issue, block/tariff snapshot, price, workflow status, placement link and cancellation/move history.

Milestone 4 stores the commercial line as an advertisement under its order. Its `ad_issues` rows are the scheduled appearance records. Every row stores its own integer minor-unit price, currency precision and block snapshot, because tariff revisions can differ across the explicitly selected issue dates. Order totals aggregate those rows on the server. Payment allocations and discount records are introduced in Milestone 5.

### AdBlockType
A configured advertising size/type belonging to a publication. Defines width/height in mm and current tariff.

### TariffHistory
Historical versions of block tariffs, including validity dates. A booked appearance stores an immutable price snapshot.

### Payment
Money received from a customer. Does not itself imply allocation to every item in an order.

### PaymentAllocation
Allocates part of a payment to an order, order item or AdPublication. Sum of allocations cannot exceed the available payment amount unless a documented credit/unallocated balance model is used.

### Refund / Reversal / Adjustment
Append-only financial correction records. Never delete or overwrite a settled financial event.

### NewspaperLayout
A versioned layout document for an issue. A draft can be edited; approved versions are immutable snapshots.

### NewspaperPage
A page within a layout version, with physical dimensions and ordered elements.

### LayoutElement
A typed object (ad frame, text, image, shape, line, page number, etc.) with geometry and type-specific content. Ad frames link to an AdPublication.

### MediaFile
Metadata for a file stored on local disk. Includes opaque storage key, original filename, MIME, size, checksum, status and resource ownership.

### LayoutTemplate
Reusable page or issue layout template.

### AuditLog
Append-only record of important business and administrative actions.

## Relationship sketch

```text
Publication 1 ── N Issue
Publication 1 ── N AdBlockType
Publication 1 ── N PublicationSchedule

Customer 1 ── N Order
Order 1 ── N OrderItem
OrderItem 1 ── 1 Advertisement (initial model; document any later change)

Advertisement 1 ── N AdPublication
Issue 1 ── N AdPublication
AdPublication N ── 1 AdBlockType (with immutable tariff snapshot)

Order 1 ── N Payment
Payment 1 ── N PaymentAllocation
PaymentAllocation ── order / order item / AdPublication (one explicit target)

Issue 1 ── N NewspaperLayout versions
NewspaperLayout 1 ── N NewspaperPage
NewspaperPage 1 ── N LayoutElement
LayoutElement ── optional AdPublication
```

## Invariants

- An AdPublication belongs to exactly one issue and one advertisement.
- A single AdPublication may be placed at most once in an issue layout.
- The same advertisement may have multiple AdPublication records across issues.
- A layout element referencing an ad must reference an existing AdPublication belonging to the same issue.
- A block type must belong to the same publication as the issue.
- The price snapshot must not change when the current tariff changes.
- Free appearances have zero charge and a required reason.
- A cancelled appearance remains in history and is not silently deleted.
- A payment's received amount is distinct from its allocations.
- A refund/reversal cannot exceed the refundable amount under the ledger rules.
- A layout version used for an export is immutable.
- Export records identify the exact layout version used.
