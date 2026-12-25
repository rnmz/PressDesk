# PressDesk regression audit

## Scope and evidence

- [x] Run a dedicated PostgreSQL 18 cluster on loopback with synthetic records. Exercise a clean schema and upgrade from migration 009 through 012 with data. Verify a customer and authenticated session after restarting the application process.
- [x] Exercise admin setup, roles, grant changes, deactivation, password changes, schedule generation and exceptions, duplicates, pricing, attachments, order states, mock payments and production.
- [x] Run the Chrome workflow twice against separate installations with the real renderer. Use browser controls through preparation and authenticated API requests for the remaining production steps. Use an HTTP renderer fixture for isolated state transition tests.
- [x] Check editor panels at 1920×1080, 1536×864, 1366×768, 1280×720, 1024×768, 768×1024 and 390×844. Capture CSS zoom at 100%, 125% and 150%. Inspect representative screenshots. Assertions check visibility, text color and clean undo state.
- [ ] Exhaust every form, dialog, keyboard path, translation, native browser zoom and accessibility state. Screenshot captures do not provide pixel-diff baselines.
- [ ] Test disconnects during financial commits, restore from paired backups, prolonged multi-user load, production TLS and real printing. Check font embedding, raster quality, line breaks and physical output independently. No PDF/X or CMYK certification.

## Transition matrix

| Entity | Allowed flow | Rejected or restricted |
| --- | --- | --- |
| Issue | planned → accepting_ads → layout_in_progress → proofing → approved_for_print → exported → published → archived | No skipped stages. Only the renderer exports. Only planned and intake issues allow metadata edits. Cancellation needs a reason and no active bookings. Cancelled issues may be archived. |
| Layout | Versioned saves through export. Changes after approval or export return to proofing. | Stale versions, published, cancelled and archived issues are read-only. Missing frames, empty pages, overlaps and size mismatches block approval. |
| Order | draft → awaiting_confirmation → confirmed → in_progress → completed | Edit only in draft. Submission and confirmation recheck intake. Cancellation requires a reason and no remaining receipts or locked placements. |
| Appearance | planned → prepared → placed → proofed → published | Confirmation precedes production. Placement and proof require a saved frame. Publication requires actual issue publication, including recorded history after archival. Cancellation and move are excluded from active totals. Move is reserved. |
| Payment | Receive → allocate → release. Refund available funds or reverse an eligible receipt. | Reject draft and cancelled orders, excess amounts and conflicting request replays. No destructive corrections. |
| Publication, block, customer | Active records participate in new orders. Historical selections keep snapshots. | Archived records are retained. Paid selections need an effective tariff. |
| Access | Active users receive additive permissions from roles. | Permission checks run on the server. Deactivation and password changes invalidate sessions. Last administrator protection applies. |

## Defects and retest record

Each row gives the reproduction, observed failure, required result, cause, change and evidence. P0 0, P1 10, P2 6, P3 0. Counts cover this review only.

| ID | Priority and module | Reproduction and prior result | Expected behavior and correction | Retest |
| --- | --- | --- | --- | --- |
| 01 | P1 Orders | Select a planned issue or pass the cutoff during a draft. Both clients accepted planned status and omitted time checks. | Require open intake before the cutoff in the picker and transaction. Recheck retained selections and confirmation. | Passed HTTP and Vitest, planned issue absent in Chrome |
| 02 | P1 Issues | Cancel or move an issue with live bookings. Status and date writes ignored bookings. | Refuse until placements are resolved. | Passed HTTP |
| 03 | P1 Orders | Prepare an awaiting order. Only drafts and cancelled orders were blocked. | Require confirmation and expose only ready materials in layout. | Passed HTTP and Chrome |
| 04 | P1 Production | Mark placement and proof without saving a frame. Only the status sequence was checked. | Match the current frame and booked size. | Passed HTTP |
| 05 | P1 Proof | Move or delete a checked frame. Proof remained valid because version saves ignored appearance state. | Revoke affected proof and record history atomically. | Passed HTTP |
| 06 | P1 Orders | Complete an order with pending appearances. The transition checked only the commercial stage. | Require publication of all remaining placements. | Passed HTTP and E2E |
| 07 | P1 Layout | Reopen an exported issue. Editing was disabled. | Allow a revision before publication, retain exports and require fresh approval. | Passed HTTP |
| 08 | P1 Issues | Change page count after saving a layout. Issue and document could diverge. | Lock page count once a version exists. | Passed HTTP |
| 09 | P1 Media | Upload only a PNG signature. MIME sniffing accepted truncated files. | Decode bounded PNG/JPEG and check PDF/WebP envelopes before rename. | Passed media and HTTP tests, partial format validation |
| 10 | P2 Editor | Open panels on desktop or mobile. Navigation selectors made text white or hid panels. | Scope navigation to direct children and use dark inspector text. | Passed Chrome at seven sizes |
| 11 | P2 Editor | Click a frame, focus fields or undo to baseline. Eager checkpoints marked the document dirty. | Record actual mutations and compare against the saved document. | Passed Chrome |
| 12 | P2 Orders | Reload a multi-date order. Unordered aggregation sometimes reversed issues. | Sort by issue date and ID in migration 010. | Failed before migration, passed repeatedly after |
| 13 | P2 Database | Read 31 cards with populated histories. Repeated sequential scans dominated. | Index both history lookups in migration 011. | Measured below |
| 14 | P2 Orders | Open a multi-ad card. Each ad triggered a separate attachment request. | Batch metadata in a repeatable-read detail response. | Passed HTTP and Chrome attachment retries |
| 15 | P2 Pricing | Select an unpriced block. Generic conflict hid the reason. | Distinguish missing tariff and unavailable block in TypeSpec and both locales. | Missing tariff passed HTTP, block message reviewed in source |
| 16 | P1 Orders | Lose the creation response after commit and retry the form. A new order number was allocated on every request. | Replay the saved draft and ad mapping using an actor-bound creation key. | HTTP and browser retry checks |

## Measurements and limitations

Synthetic SQL data included 20 publications, 1,000 issues, 5,000 customers, 10,000 orders, 20,000 ads, 40,000 appearances, 10,000 receipts and 50,000 history rows. A local EXPLAIN ANALYZE sample for the latest 31 complete cards took 445.472 ms before and 28.378 ms after migrations 010 and 011. Filtered customer lookup took 1.337 ms and an issue placement count took 0.058 ms after migration. These are individual SQL samples, with no browser latency or concurrency guarantee.

Go tests, race detector, vet, formatting, TypeSpec compilation, repeat generation hash, Vue type check, Prettier, 11 Vitest tests and production build passed. The final verbose Go run had 24 top-level passes. Windows denied symlink creation for TestStoreRejectsSymlink. PostgreSQL reconnection, HTTP integration and real Chromium tests ran. Ordinary package coverage was 24.1%. Cross-package statement coverage including HTTP calls and generated code was 78.0%. Layout save and export were 65.8% and 68.9%. Payment receive and apply were 80.6% and 84.5%. Startup and exceptional renderer paths need additional instrumentation.

The E2E suite requires a fresh installation, PRESSDESK_TEST_ORIGIN and PRESSDESK_SETUP_TOKEN. Set PRESSDESK_CHROMIUM_PATH on the server and PRESSDESK_TEST_CHROMIUM on the test runner to include the 16-page real PDF branch. The browser test interrupts the new order response after commit and retries the same form. The production branch verifies concurrent replay of a mock receipt, rejection of overpayment, conflicting layout saves, paid and free ads, two downloads, separate publication and archival. The Go Chromium fixture checks two pages, A4 dimensions, Cyrillic input, image input and overflow rejection.

The review supports a supervised pilot. Production acceptance remains open. Order retry protection is scoped to the open form. Check the order list after closing it. The suite does not establish full dependency currency, every status combination, every locale string or freedom from defects.
