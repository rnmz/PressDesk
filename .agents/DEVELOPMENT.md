# PressDesk development guide

[Project overview](../README.md) · [Technology choices](TECH_STACK.md) · [Product specification](PRODUCT_SPEC.md)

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
If Windows blocks the default database port 55438 or another process uses it,
the launcher prints a temporary port and uses it for this run. An explicit
port must be available. Check `%LOCALAPPDATA%\PressDesk\postgres.log` for
PostgreSQL startup errors.
Local data lives under `%LOCALAPPDATA%\PressDesk`. Stop the application with
Ctrl+C. Keep that directory private and include it in backups.

On the first visit, enter the setup code printed in the terminal and create
an administrator account with a password of at least 12 characters. On later
visits, sign in with that account.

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

## v2 beta verification

Migration 016 adds issue expenses and per-user layout recovery. Use an isolated database for upgrade checks. Run the browser workflow against a fresh installation for each locale. Set `PRESSDESK_UI_CAPTURE` to an absolute output directory to capture the dashboard, alerts, booking map and reports at 1366 and 390 pixels. Review captures for test data before copying selected PNGs into the user guides.
