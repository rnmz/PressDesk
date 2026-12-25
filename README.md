# PressDesk

PressDesk is a multi-user web application for managing newspaper advertising and
issue planning. It brings customers, orders, advertising rates, production
statuses and simulated payments into one workspace.

## Features

- Manage multiple publications with independent formats, time zones and schedules.
- Plan issues in calendar, list and deadline views. Generate issues from a schedule
  after reviewing the proposed dates.
- Maintain customer records, advertising blocks and dated tariff revisions.
- Create paid or free advertisements, select issues and preserve the price
  applicable to each placement.
- Track order and placement statuses separately from issue publication.
- Record simulated payments, allocations, refunds and reversals with an audit trail.
- Manage users and permission-based roles. English-first interface with Russian localization.
- Upload and download advertisement attachments through authorized endpoints.
- Edit issue layouts, validate placements and generate downloadable PDF exports
  from saved layout versions.

PDF output uses local Chromium and produces RGB PDFs. PDF/X, CMYK, ICC profiles
and automatic bleed marks are not certified. Payments are simulated.

## Project status

PressDesk v1 scope is closed. It covers publications, schedules and issues,
customers, advertising blocks and tariffs, orders and advertisements,
attachments, simulated payments, issue layouts and PDF export. Remaining
features and operational checks are tracked in the
[post-v1 backlog](docs/ROADMAP.md#post-v1-backlog-not-part-of-v1). See
[AUDIT.md](docs/AUDIT.md) for the latest regression review and known
limitations, and [SECURITY.md](docs/SECURITY.md) before exposing an installation
beyond local development.

## Quick start on Windows

### Prerequisites

- Go 1.27.4
- Node.js 26.13 with npm
- PostgreSQL 18
- Google Chrome, Microsoft Edge or Chromium for PDF export
- Windows PowerShell 5.1

From the repository root, run

```powershell
.\Start-PressDesk.cmd
```

The launcher builds the application and starts a dedicated local PostgreSQL
instance. Open [http://127.0.0.1:8080](http://127.0.0.1:8080).
It installs frontend dependencies when needed and uses pnpm 11.25.0 if pnpm
is unavailable.

To choose different ports, pass `-Port` and `-DatabasePort` to the launcher.
Local data lives under `%LOCALAPPDATA%\PressDesk`. Stop the application with
Ctrl+C. Keep that directory private and include it in backups.

On the first visit, enter the setup code printed in the terminal and create
an administrator account with a password of at least 12 characters. On later
visits, sign in with that account. The interface opens in English; choose
Russian from the language selector if needed.

## Docker Compose for development

Copy `.env.example` to `.env` and set `POSTGRES_PASSWORD` to a random
alphanumeric value and `PRESSDESK_SETUP_TOKEN` to an independent random
value of at least 32 characters. Do not commit the file.

```sh
docker compose up
```

Open [http://127.0.0.1:5173](http://127.0.0.1:5173). The database and file
storage use named volumes. This Compose configuration is intended for local
development.

## First workflow

1. Sign in as an administrator and create a publication.
2. Configure its schedule, preview dates and generate issues. Open intake for each issue you intend to sell.
3. Add an advertising block and assign a tariff.
4. Create a customer and an order. Select the issues for each advertisement.
5. Submit and confirm the draft before intake closes. Mark materials ready. Record a simulated payment if needed.
6. Update placement and issue statuses as work progresses. Confirm publication
   only after the issue has actually appeared.

Open an issue and select **Open layout and PDF**. Place its advertisements, add
editorial text or shapes, and save a version. Advance the issue to proofing,
complete placement proofing in the orders, and approve the issue in its card.
Return to the layout to create and download the PDF. Editing an approved or exported
layout returns it to proofing.

Chromium is detected on standard Windows, macOS and Linux paths. Set
PRESSDESK_CHROMIUM_PATH to an absolute executable path when needed. The
renderer runs with the browser sandbox enabled. PDF attachments cannot be
embedded in a page; choose a JPG, PNG or WebP attachment or use the ad text.

The in-app Help section and [user guide](docs/USER_GUIDE.md) explain the
individual screens and actions.

## Architecture

| Component | Technology |
| --- | --- |
| Backend | Go modular monolith |
| Frontend | Vue 3, TypeScript, Vite |
| Database | PostgreSQL with versioned migrations |
| API contract | TypeSpec, compiled to OpenAPI 3.1 |
| File storage | Server-local filesystem |

```text
api/       TypeSpec API definitions
backend/   Go application, migrations and tests
frontend/  Vue application and browser tests
docs/      Product, architecture and operational documentation
```

## Native development

Use a dedicated PostgreSQL database with schema creation privileges. Set
`PRESSDESK_DATABASE_URL`, `PRESSDESK_SETUP_TOKEN` and
`PRESSDESK_ENV=development` in the backend process environment. The Go
application does not load `.env` automatically.

Run the API from `backend/`

```sh
go run .
```

Run the frontend from `frontend/`

```sh
pnpm install --frozen-lockfile
pnpm dev
```

If `pnpm` is unavailable, use `npx pnpm@11.25.0` in place of `pnpm`.

Vite proxies `/api` to the local backend. To serve a built UI from Go, set
`PRESSDESK_WEB_DIR` to the absolute path of `frontend/dist`.
Set `PRESSDESK_DATA_DIR` to an absolute, persistent directory outside the
source tree for uploaded files.

## Configuration

| Variable | Purpose |
| --- | --- |
| `PRESSDESK_DATABASE_URL` | PostgreSQL connection URL (required) |
| `PRESSDESK_SETUP_TOKEN` | One-time bootstrap code, at least 32 characters; required for first setup |
| `PRESSDESK_DATA_DIR` | Absolute persistent directory for uploaded files and PDF exports; defaults to `<OS user config>/PressDesk/data` |
| `PRESSDESK_HTTP_ADDR` | API listen address; default `127.0.0.1:8080` |
| `PRESSDESK_ENV` | Set to `development` to allow non-Secure cookies over HTTP; any other value requires HTTPS |
| `PRESSDESK_WEB_DIR` | Optional absolute path to a built `frontend/dist` served by Go |
| `PRESSDESK_CHROMIUM_PATH` | Optional absolute path to the Chromium/Chrome executable used for PDF export |
| `PRESSDESK_MAX_UPLOAD_BYTES` | Lower the default 20 MiB attachment limit (`1`–`20971520`) |
| `PRESSDESK_LOG_LEVEL` | Structured log level; default `info` |

The Go application does not load `.env` automatically. `.env.example` documents
the variables used by Docker Compose.

## API and checks

Edit the TypeSpec files in `api/` to change the API. Generate the OpenAPI
intermediate and TypeScript types from that directory

```sh
pnpm install --frozen-lockfile
pnpm build
```

The OpenAPI intermediate is generated and ignored. The generated
`frontend/src/contract.d.ts` is checked in.

From `backend/`

```sh
go test ./...
go vet ./...
```

Set `PRESSDESK_TEST_DATABASE_URL` to a disposable PostgreSQL database with
`CREATEDB` privileges to run integration tests. Set `PRESSDESK_TEST_CHROMIUM` to
an absolute Chromium executable path to run the real PDF rendering regression
test.

From `frontend/`

```sh
pnpm check
pnpm test
pnpm build
```

For Playwright, start a fresh disposable instance, set
`PRESSDESK_TEST_ORIGIN` and `PRESSDESK_SETUP_TOKEN` for that instance, then
run `pnpm exec playwright test`. The test creates its initial administrator.
The default browser channel is Chrome; set `CHROME_CHANNEL` to override it.
The suite runs against the English UI by default; set
`PRESSDESK_TEST_LOCALE=ru` to run the Russian variant. Set
`PRESSDESK_CHROMIUM_PATH` on the server and test runner to include the real
Chromium PDF branch.

## Documentation and security

- [Product specification](docs/PRODUCT_SPEC.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Domain model](docs/DOMAIN_MODEL.md)
- [API contract](docs/API_CONTRACT.md)
- [User guide](docs/USER_GUIDE.md) · [Руководство пользователя](docs/ru/USER_GUIDE.md)
- [Editor specification](docs/EDITOR_SPEC.md)
- [Roadmap](docs/ROADMAP.md)
- [Architecture decisions](docs/DECISIONS.md)
- [Regression audit](docs/AUDIT.md)
- [Security and deployment](docs/SECURITY.md)
- [File storage and backups](docs/FILE_STORAGE.md)

For network deployments, use HTTPS, restrict access to PostgreSQL and the
storage directory, and remove the bootstrap token after setup. Back up
PostgreSQL and the file directory together. See the security guide before
deploying beyond local development.
