# PressDesk

**Advertising sales, issue planning and page layout for newspapers and magazines.**

PressDesk is a self-hosted web app for teams that sell advertising and produce print issues. Sales staff book ads against specific issues. Designers see which placements still need space. Editors check proofs, approve the issue and record when it was published.

[Quick start](#quick-start) · [User guide](docs/en/USER_GUIDE.md) · [Development](docs/en/DEVELOPMENT.md) · [Architecture](docs/en/ARCHITECTURE.md) · [The Unlicense](LICENSE)

![PressDesk monthly production report with issue dates, deadlines and advertising sales](docs/en/images/reports.png)

## From booking to publication

A bookstore buys a quarter-page ad in three consecutive issues. Enter the order once. Each placement keeps its agreed price and has its own production status. If the second issue runs late, the team can see which deadline slipped without changing the other two bookings.

| Stage | What the team can do |
| --- | --- |
| **Plan** | Set publication formats, schedules and deadlines. Preview issue dates before adding them to the calendar. |
| **Sell** | Choose ad sizes and rates, attach artwork and book one or more issues per order. |
| **Design** | Reuse page masters, fonts and logos. Import a PDF page, edit text and images, and link artwork to a booking. |
| **Proof** | Check for missing placements, overlapping frames and text overflow. Download a single-page proof before approving the issue. |
| **Publish** | Export a saved layout, retain previous PDFs and record the actual publication date separately. |
| **Review** | Compare scheduled and actual dates, inspect sales by issue or salesperson, and download CSV reports. |

![PressDesk layout editor with a selected frame, page controls and dimensions in millimetres](docs/en/images/layout.png)

## Quick start

### Docker Compose

Copy [`.env.example`](.env.example) to `.env`. Set `POSTGRES_PASSWORD` to a random alphanumeric password and `PRESSDESK_SETUP_TOKEN` to a separate random value of at least 32 characters. Keep this file private.

```sh
docker compose up --build
```

Open [127.0.0.1:5173](http://127.0.0.1:5173) and use your setup token to create the first administrator. Compose persists the database and uploaded files in named volumes.

### Create your first issue

1. In **Publications**, create a title and set its page format.
2. In **Issues**, add an issue and open it for bookings.
3. In **Blocks and tariffs**, define a block and a rate valid for the issue.
4. Add a customer, create an order and select the issue. Confirm the order and mark the materials ready.
5. Open **Layout and PDF**, place the ad and save a version. Follow the [proofing and approval steps](docs/en/USER_GUIDE.md#layout-and-pdf) to export the issue.

## Before you deploy

- **Payments are simulated.** The ledger tracks allocations, refunds and reversals. PressDesk does not charge customers.
- **PDF output is RGB.** Confirm the printer’s requirements for PDF/X, CMYK and color profiles. Imported scans remain images. Text extraction does not include OCR.
- **The local setup uses HTTP.** Read the [deployment guide](docs/en/SECURITY.md) before allowing network access. Back up PostgreSQL and the [file store](docs/en/FILE_STORAGE.md) together.

## Inside the repository

| Directory | Contents |
| --- | --- |
| [`backend/`](backend/) | Go service, PostgreSQL migrations, file storage and Chromium PDF rendering |
| [`frontend/`](frontend/) | Vue 3, TypeScript, Vite and Playwright browser tests |
| [`api/`](api/) | TypeSpec definitions used to generate OpenAPI and client types |
| [`docs/en/`](docs/en/) | Product specifications, operating guides and engineering decisions |

## License

PressDesk is dedicated to the public domain under [The Unlicense](LICENSE).
