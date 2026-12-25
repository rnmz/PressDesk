# PressDesk — Product Specification

## 1. Product

PressDesk is a multi-user newspaper publishing operations system. It manages the commercial and editorial lifecycle of print advertisements and newspaper issues:

**customer → order → advertisement → scheduled publication → layout → proofing → PDF → printed/published archive**

The initial product is a desktop-first browser application. It is not a page-design toy: it must connect orders, pricing, payments, issue planning and the actual page layout.

## 2. Users and permissions

Initial roles:

- **Administrator** — manages users, roles, publications, schedules, tariffs, block types, categories, settings and system-wide reports.
- **Operator** — manages customers, orders, advertisements, issue selections and payments according to granted permissions.
- **Editor** — manages issue layouts, page composition, proofing and print exports.
- **Viewer** — read-only access where granted.

Implement permission-based RBAC, not role-name checks scattered through the code. Permissions must be enforced by the backend. An administrator can assign permissions to roles. Preserve audit history for permission changes.

## 3. Publications

The installation may contain one or many publications. Each publication has independent:

- Name, description, logo and active/archive status.
- Page dimensions, orientation, default margins and page count defaults.
- Currency and timezone.
- Issue numbering rules.
- Publishing schedule and exceptions.
- Advertisement intake deadline rules.
- Advertising block types and tariffs.
- Print/export settings.

Do not assume that every publication is weekly. Support daily, selected weekdays, multiple days per week, monthly and manually scheduled issues.

## 4. Schedules and issues

A schedule defines planned issue creation and deadlines. Support:

- Daily, weekly, selected weekdays, multiple times per week, monthly and manual schedules.
- Local publication timezone.
- Intake deadline and optional layout/proof deadlines.
- Exceptions, holidays, skipped dates and manually added issues.

Create future issues from schedules idempotently. Re-running the generator must not create duplicates. Administrators may edit or cancel generated issues.

Issue statuses:

`planned → accepting_ads → layout_in_progress → proofing → approved_for_print → exported → published`

Also support `cancelled` and `archived`. Status transitions must be validated and audited. "Exported" is not "published".

Each issue has a unique publication-scoped issue number and issue date, intake deadline, page list, planned advertisements, layout versions, exports and status history.

## 5. Advertising blocks and tariffs

Administrators define reusable block types per publication:

- Name/code and description.
- Width and height in millimetres.
- Price and currency.
- Active date range and active/inactive state.
- Optional constraints, such as allowed orientation or minimum dimensions.

Operators select from active configured block types. They do not invent dimensions in the standard order form.

Tariff changes must preserve history. Snapshot the selected block name, dimensions, tariff, currency and applicable date into the priced order/publication record. Old orders must not change when an administrator edits a tariff.

A publication may offer free advertisements. Free advertisements still consume page area and go through the same editorial workflow.

## 6. Customers

Support individuals and organizations:

- Display name / legal name.
- Phone, email and postal address.
- Optional company registration/tax details.
- Internal notes and tags.
- Active/archived state.
- Order and payment history.
- Outstanding balance summary.

Search by name, phone, email and organization details. Warn about likely duplicates; do not automatically merge records.

## 7. Orders

One order can contain multiple advertisements. Advertisements may belong to different publications.

An order includes:

- Unique human-readable number.
- Customer, creation date and responsible operator.
- One or more order items/advertisements.
- Discounts and adjustments with reasons.
- Gross amount, discount, total, paid amount and outstanding amount.
- Notes and status history.

Statuses should represent the commercial workflow, for example:

`draft → awaiting_confirmation → confirmed → in_progress → completed`

Also support `cancelled`. Payment status is calculated independently and must not be overloaded into the order status.

## 8. Advertisements

Each advertisement has:

- Type: paid or free.
- Category configured by administrator.
- Headline and body.
- Contact details shown in the advertisement.
- Optional images and attachments.
- Publication and selected advertising block type.
- Internal notes and customer-provided content.
- Status and moderation history.

Free advertisements require a reason, such as public service, municipal/administrative, social, concession, internal or other. The reason is required and auditable.

The order item captures the commercial promise. A separate scheduled-publication entity captures each appearance in a particular issue. This allows one advertisement to appear in several issues with independent status, price and placement.

## 9. Scheduled publications

A scheduled publication is one appearance of an advertisement in one issue. It records:

- Advertisement and issue.
- Selected block type and tariff snapshot.
- Price, discount and free-ad reason where applicable.
- Status: planned, prepared, placed, proofed, cancelled, moved or published.
- Assigned page and layout element when placed.
- Position/placement metadata.
- Cancellation or move reason and history.

The operator explicitly selects issue dates. Do not silently repeat an advertisement into future issues.

## 10. Payments and financial records

Support:

- Full order payment.
- Partial payment and prepayment.
- Multiple payments per order.
- Payment allocated to selected order items or scheduled appearances.
- Cash, card, bank transfer and configurable methods.
- Refunds, reversals and adjustments.

A payment may be received before every advertisement is scheduled. Allocation must be explicit and auditable. Avoid double-counting: the system must distinguish received money from allocations.

Use integer minor currency units or a decimal library with explicit currency precision. Never use `float32`/`float64` for money.

Financial records are immutable. Corrections use reversal/refund/adjustment records. Derive balances from ledger entries and allocations; do not let users directly edit a calculated paid total.

## 11. Newspaper page editor

The editor is a core product feature, not a later optional add-on.

### Workspace

- Issue and page navigator.
- Central page workspace with zoom and fit-to-page.
- Rulers, guides, grid and snapping.
- Layers/object list.
- Available scheduled advertisements panel.
- Properties inspector.
- Undo/redo and autosave state.
- Keyboard shortcuts.

### Page setup

- Physical page size in millimetres.
- Portrait/landscape orientation.
- Margins, columns and gutter.
- Bleed and safe area settings.
- Page background and page numbering.
- Per-page overrides where permitted.

### Objects

- Advertisement frames linked to scheduled-publication records.
- Text boxes and headlines.
- Images.
- Lines, rectangles and separators.
- Static/editorial blocks.
- Page numbers and simple decorative elements.

Objects can be created, moved, resized, rotated where supported, copied, duplicated, grouped, locked, hidden and reordered. Multi-select and undo/redo are required.

An advertisement frame must retain a stable link to its scheduled publication. Duplicating a frame must not create a second publication record.

### Text and images

- Text formatting: font family, size, weight, italic, alignment, line-height, color and padding.
- Support Unicode and Cyrillic.
- Support uploaded fonts only where licensing permits; validate and register them safely.
- Images preserve aspect ratio by default and offer contain/cover/crop controls.
- Text overflow and image resolution issues must be visible to the editor.

### Validation

Show warnings/errors for:

- Objects outside page bounds or bleed.
- Overlapping objects where overlap is not intentional.
- Advertisements not placed.
- Duplicate placement of one scheduled publication.
- Mismatched block dimensions.
- Text overflow.
- Missing or low-resolution images.
- Missing required fonts.
- Empty pages or unassigned scheduled publications.

Warnings must be distinguishable from blocking errors. Administrators/editors may override selected warnings with a recorded reason. Blocking errors must prevent print export.

### Templates and versions

- Save reusable page templates.
- Save issue templates.
- Autosave drafts.
- Maintain immutable layout versions/snapshots.
- Restore an earlier version as a new version.
- Keep editable layout source separate from generated PDF files.

## 12. PDF and print output

Initial output:

- PDF at exact physical page dimensions.
- Embedded/available fonts where Chromium permits.
- Correct page order and margins.
- Background graphics enabled.
- No browser headers/footers.
- Stable output from a saved layout version.

The renderer must use the canonical layout document and a deterministic render template, not a screenshot of the editor.

Advanced professional prepress requirements (CMYK conversion, ICC output profiles, PDF/X compliance, crop marks, bleed automation and trapping) must be treated as a separately validated capability. Do not claim PDF/X or professional CMYK compliance without tests against suitable prepress tools and sample print workflows.

Store every export with the source layout version, renderer version, creation time, page count, checksum and export settings.

## 13. Dashboard and reports

Dashboard indicators:

- Orders and revenue by period.
- Outstanding balances.
- Upcoming issue deadlines.
- Issue production status.
- Advertisements awaiting placement/proof.
- Paid versus free area and count.

Reports:

- Revenue by publication, period, block type and operator.
- Paid/free advertisement count and area.
- Customer balances and aging.
- Issue occupancy and unused area.
- Cancelled/moved publications.
- Payment and refund history.

Export CSV and XLSX initially. PDF report export may reuse the PDF renderer.

## 14. Search, archive and audit

Search customers, orders, advertisements, issue numbers, publication dates and advertisement text. Use PostgreSQL full-text search where useful.

Archive customers, orders, advertisements, issues, layouts and exports without destroying history.

Audit important actions: actor, timestamp, entity, action, previous/new values or structured diff, reason and request correlation ID. Never store secrets in audit payloads.

## 15. Non-functional requirements

- Multi-user access with server-side RBAC.
- Transactional business operations.
- Reliable backups and documented restore process.
- Configurable local filesystem data directory.
- Safe upload/download handling.
- UTC timestamps and publication-local timezone display.
- Localization-ready UI; initial language can be selected during implementation.
- Responsive enough for tablets, but optimized for desktop.
- Keyboard-accessible core workflows.
- No dependence on external cloud storage.
