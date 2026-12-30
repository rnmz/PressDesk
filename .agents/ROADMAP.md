# PressDesk — Implementation Roadmap

Build in vertical slices. Keep the application runnable at every milestone. Do not implement every screen with mock data first.

> **v1 status (closed 2026-12-25).** The v1 scope is complete for the delivered workflow: **customer → order → advertisement → issue selection → payment → layout → proofing → PDF → archive**. Everything checked below is implemented and covered by automated tests or browser verification. Items that are intentionally not part of v1 are listed under [Post-v1 backlog](#post-v1-backlog-not-part-of-v1) and are not required for v1 acceptance.

## Milestone 0 — Repository foundation

- [x] Monorepo structure and development instructions.
- [x] Go service bootstrap, configuration and structured logging.
- [x] Vue 3 + TypeScript + Vite bootstrap.
- [x] PostgreSQL connection and migration runner.
- [x] Health/readiness endpoints.
- [x] Docker Compose definitions for local PostgreSQL and app development.
- [x] CI workflow definitions: formatting, tests, type-check and build.

Docker Compose startup and hosted GitHub Actions execution are environment-level checks recorded in the post-v1 backlog.

## Milestone 1 — Authentication and administration

- [x] Login/logout/current-user.
- [x] Secure password hashing (Argon2id) and session handling.
- [x] Users, roles and permission assignment.
- [x] Audit log foundation.
- [x] Publication CRUD, archive, dimensions, margins, bleed, pages, currency, timezone and numbering prefix.
- [x] Responsive application shell and navigation.
- [x] English default roles (Administrator, Operator, Editor, Viewer) and upgrade migration.

## Milestone 2 — Schedules and issues

- [x] Publication schedules and exceptions.
- [x] Idempotent issue generation.
- [x] Manual issue creation/edit/cancellation.
- [x] Issue status workflow.
- [x] Issue list, calendar and detail screen.

## Milestone 3 — Customers, block types and tariffs

- [x] Customer CRUD/search/archive.
- [x] Advertising block type CRUD.
- [x] Tariff history and effective dates.
- [x] Duplicate-customer warnings.
- [x] Publication-specific currency/timezone handling.

## Milestone 4 — Orders and advertisements

- [x] Order creation with multiple advertisements across issues.
- [x] Advertisement content and local file attachments.
- [x] Paid/free classification and mandatory free reason.
- [x] Manual selection of issue appearances.
- [x] Appearance records with tariff, block and price snapshots per issue.
- [x] Order totals calculated on server with integer minor units.
- [x] Order and appearance status workflows with audit history.
- [x] Active order projections exclude cancelled and moved appearances.

## Milestone 5 — Payments

- [x] Record full/partial/prepayments in the simulator.
- [x] Payment allocations to order, advertisement or appearance; default allocation to the whole order with optional detail.
- [x] Refund and reversal workflow in the simulator.
- [x] Customer balance and order balance views.
- [x] Currency validation, zero-total handling and target-limit enforcement.
- [x] Payment retry, partial release, allocation limit and refund tests.

## Milestone 6 — Page editor foundation

- [x] Canonical versioned layout JSON schema.
- [x] Page workspace and page navigation.
- [x] Physical mm coordinate model.
- [x] Add/move/resize/select elements.
- [x] Advertisement placement linked to AdPublication.
- [x] Plain text boxes and advertisement image selection.
- [x] Save/load with optimistic concurrency.
- [x] Undo/redo.
- [x] Layout validation panel.
- [x] Blocking checks for empty pages, missing or mismatched advertisements, overlaps, unavailable advertisements and renderer overflow.

## Milestone 7 — PDF export and issue approval

- [x] Isolated Chromium renderer controlled by Go.
- [x] Exact page dimensions and print CSS.
- [x] Multi-page issue export.
- [x] Export history and checksums.
- [x] Approval and export blocking rules.
- [x] Renderer readiness verification against the body status attribute.
- [x] Optional real-Chromium PDF regression test.

## Localization and interface review

- [x] English-first interface with Russian as the second language.
- [x] Key-based `en.json` / `ru.json` dictionaries with `t("namespace.key")` calls.
- [x] Help content, audit labels, error messages, statuses and permissions localized through the dictionaries.
- [x] Explain order and placement actions and confirm status changes.
- [x] Clarify issue scheduling, publication settings and payment allocation.
- [x] Exclude cancelled placements from active totals and retain publication history after archival.
- [x] Exercise the main operator and restricted-access flows in a browser.
- [x] Separate order, payment and placement information in the order card and explain cancellation restrictions.
- [x] Group navigation and role permissions by work area, and clarify order entry, payment actions and issue deadlines.
- [x] Stage advertisement attachments during order entry and retry uploads against the saved draft.
- [x] Block issue approval and export status until active placements are confirmed and proofed.
- [x] Exercise both English and Russian browser flows.

## Backend test coverage

Run the backend tests from `backend` with `go test ./...`. PostgreSQL integration tests require `PRESSDESK_TEST_DATABASE_URL` to point to a disposable database on a server where the test user can create and drop databases. Without it, integration tests are skipped.

To include service calls exercised by HTTP tests in the coverage report, run `go test -count=1 -coverpkg=pressdesk/... -coverprofile=coverage.out ./...`, then `go tool cover -func=coverage.out`. The profile contains statement coverage, including generated database code. Review uncovered business and error paths alongside the total percentage.

- [x] Test permission escalation boundaries and session invalidation.
- [x] Test payment retries, partial releases, allocation limits and refunds.
- [x] Test request body limits, payment currency handling, active order projections and upload error classification.
- [x] Test English/Russian dictionary parity and browser flows.

## Workflow regression review

- [x] Enforce intake status and cutoff at order save, submission and confirmation.
- [x] Recheck placement and proof after frame edits and preserve prior exports.
- [x] Benchmark order history reads and batch attachment metadata.
- [x] Exercise paid and free placements through repeated Chromium exports and archival.
- [x] Keep layout writes, uploads, HTTP error contracts and PDF readiness behavior covered by regression tests.

## Post-v1 backlog (not part of v1)

The following items are intentionally deferred. They are not required for v1 acceptance and should be scheduled only with a concrete product need.

### Verification and operations

- [x] Handle unavailable default PostgreSQL ports in the Windows launcher.

- [ ] Verify Docker Compose startup and hosted GitHub Actions execution in the target environment.
- [ ] Complete cross-browser, accessibility, restore and print acceptance checks listed in `AUDIT.md`.
- [ ] Backup and restore scripts with periodic restore tests.
- [ ] Deployment guide and operational runbook.
- [ ] Security review, permission matrix expansion and dependency vulnerability scanning.
- [ ] Performance checks with realistic production data.

### Product features

- [ ] Publication logos and renderer-specific print profiles.
- [ ] Order-level discounts and adjustments with reasons.
- [ ] Separate financial adjustments and financial ledger reports.
- [ ] Dashboard and core reports.
- [ ] CSV/XLSX exports.
- [ ] Global search and archive across all entities.
- [ ] Admin-configured advertisement categories.
- [ ] Rich-text formatting and standalone image elements in the editor.
- [ ] Editor autosave, guides, rulers, grid, snapping, multi-select, grouping, layer ordering and page/issue templates.
- [ ] Warning overrides with recorded reasons for non-blocking layout warnings.
- [ ] Regression fixtures for page sizes, fonts, images and page breaks.
- [ ] Email/SMS notifications.
- [ ] Optional desktop wrapper.

### Advanced prepress

- [ ] CMYK conversion, ICC profiles, PDF/X compliance, crop marks and automated bleed/trapping workflows. These require independent prepress validation and are not claimed by the current RGB Chromium renderer.

- [x] Monthly layout browser, release timing, sales by issue, order creator and block, CSV export and mutually exclusive ad/placement allocations.

- [x] Display available allocation limits, require explicit selection during target search and filter monthly CSV and totals together by release timing and issue.

- [x] Issue-specific order list, placement progress, direct completion after publication, live layout checks, frame navigation and free-space placement.

- [x] Trim and bleed boxes, opt-in edge image cover, source PPI warnings, safe-area guides, zoom, typography controls and one-page draft PDF proofs.

- [x] Publication design revisions, custom embedded fonts, master pages, logo, grid, reusable styles, running text, PDF backgrounds and finished artwork pages.

- [x] Editable PDF page import, raster layers, ad linking and local copy edits.

- [x] Organize documentation by language and publish a screenshot-based project overview.

- [x] Monthly dashboard, notification inbox, order balances, issue costs and CSV results, page reservations, private recovery drafts and shared version history.
- [x] Atomic frame release on cancellation, cross-page moves, ad collision checks and draft revision protection.
