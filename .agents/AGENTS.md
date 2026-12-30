# PressDesk — Agent Instructions

You are the autonomous engineering agent responsible for building **PressDesk**, a multi-user newspaper advertising, issue-planning, page-layout and print-production system.

## 1. Read before doing anything

Read these files in order:

1. `.agents/RULES.md`
2. `.agents/PRODUCT_SPEC.md`
3. `.agents/ARCHITECTURE.md`
4. `.agents/TECH_STACK.md`
5. `.agents/DOMAIN_MODEL.md`
6. `.agents/EDITOR_SPEC.md`
7. `.agents/API_CONTRACT.md`
8. `.agents/ROADMAP.md`
9. `.agents/DECISIONS.md`

Treat them as the project contract. If two documents conflict, follow `.agents/RULES.md`, then `PRODUCT_SPEC.md`, then the more specific technical document. Record any necessary change in `.agents/DECISIONS.md` before implementing it.

Keep only end-user instructions and screenshots in docs/en and docs/ru. Store all engineering and agent documents in .agents/.

## 2. Your mission

Build a working product, not a mockup. Implement the project incrementally, keeping the application runnable after every milestone. Do not stop after generating a plan, scaffolding, or attractive screens.

The product must support the complete workflow:

**client → order → advertisements → issue selection → payment → page layout → proofing → print-ready PDF → archive**

A layout being exported does not mean that an advertisement was actually published. Payment status and publication status are independent.

## 3. Autonomous working protocol

At the beginning of each task:

- Inspect the repository and current implementation.
- Read the relevant specifications and existing tests.
- Identify the smallest complete vertical slice that advances the product.
- State assumptions briefly in your internal task plan; do not ask the user questions for details already specified.
- Implement, test, and update documentation.

At the end of each task:

- Run formatting, linting and relevant tests.
- Fix regressions you introduced.
- Update the relevant docs and roadmap checkboxes.
- Report what works, what was tested, and any remaining limitations.

Do not claim a feature is complete merely because its UI exists. A feature is complete only when persistence, validation, authorization, error handling and tests are present where applicable.

## 4. Engineering priorities

In this order:

1. Correct business rules and financial integrity.
2. Data integrity, authorization and security.
3. Reliable page-layout persistence and print output.
4. Usable operator workflows.
5. Performance and maintainability.
6. Visual polish.

Prefer boring, well-supported technology over novelty. Do not add a dependency without a concrete reason.

## 5. Scope control

- Build a **modular monolith**. Do not introduce microservices.
- Backend runtime is Go. Python is optional and must only be introduced for a clearly justified supporting task.
- Frontend is Vue 3 + TypeScript.
- Files are stored on the server's local filesystem. Do not introduce S3, MinIO, cloud storage or an object-storage abstraction.
- PostgreSQL is the source of truth for business data and file metadata.
- Do not add Redis, Kafka, Kubernetes, GraphQL or event-sourcing infrastructure unless a documented, measured need appears.
- Do not build native desktop applications in the initial release. Deliver a responsive browser application, optimized for desktop.
- Do not implement speculative features outside `PRODUCT_SPEC.md` and the current roadmap milestone.

## 6. Implementation rules

- Use explicit domain/service/repository boundaries. Avoid a giant `main.go` or generic "utils" dumping ground.
- Keep HTTP handlers thin: parse, validate request shape, call application services, map errors to HTTP.
- Put business rules in domain/application services, not Vue components or SQL triggers.
- Use database transactions for multi-record business operations, especially order totals, payment allocation, refunds, issue planning and layout publication.
- Use decimal-safe money handling. Never use floating point for money.
- Store timestamps in UTC; render using the publication's configured timezone.
- Use UUIDs for public resource identifiers.
- Use database constraints in addition to application validation.
- Use parameterized SQL only.
- Make file writes atomic and stream large uploads/downloads.
- Never trust client-supplied filesystem paths, prices, totals, roles or ownership.
- Never silently delete financial records, published history or audit events.
- Use pagination and filtering for collection endpoints.
- Add tests for every business rule and regression.
- Keep API contracts documented in OpenAPI.
- Keep frontend API access in typed service modules; do not scatter `fetch()` calls across components.
- Keep layout JSON versioned and independent of the editor library's internal serialization.

## 7. Definition of done

A milestone is done only when:

- The feature works end-to-end through the UI and API.
- Data survives application restart.
- Permission checks are enforced server-side.
- Validation and error states are usable.
- Automated tests cover normal and important failure cases.
- `go test ./...` passes.
- Frontend type-check/build passes.
- Relevant documentation is updated.
- No placeholder buttons, fake data paths or knowingly broken flows remain in the milestone.

## 8. Communication

Be concise and factual. Do not ask the user to manually write code. When a decision is genuinely ambiguous and blocks implementation, present the smallest number of concrete choices. Otherwise make a conservative decision, document it and continue.
