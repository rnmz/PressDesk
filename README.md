# PressDesk · v2 beta

**Advertising sales, issue planning and page layout for newspapers and magazines.**

PressDesk is a self-hosted web app for teams that sell advertising and produce print issues. Sales staff book ads against specific issues. Designers see which placements still need space. Editors check proofs, approve the issue and record when it was published.

[What’s new](#whats-new-in-v2-beta) · [Quick start](#quick-start) · [User guide](docs/en/USER_GUIDE.md) · [Running PressDesk](docs/en/OPERATIONS.md) · [The Unlicense](LICENSE)

![PressDesk dashboard showing issue progress, sales and missing artwork](docs/en/images/dashboard.png)

## What's new in v2 beta

**Start the day on the dashboard.** Choose a publication and month to see active issues, booked sales and unread alerts. Open an issue or its layout directly. [Notifications](docs/en/USER_GUIDE.md#dashboard-and-notifications) flag deadlines within 48 hours, overdue work, missing materials and outstanding balances.

**Reserve space before artwork arrives.** Pick a confirmed ad and a page that fits its booked dimensions. Move the frame between pages without losing its contents. Cancelling a placement releases its space and preserves the previous layout in [version history](docs/en/USER_GUIDE.md#reservations-and-recovery).

**Recover work without publishing a revision.** PressDesk autosaves a private draft on the server. Save a version when the team should see your changes. You can reopen an earlier version without overwriting history.

**Check the economics of each issue.** Record costs and compare them with booked ad sales. [Reports](docs/en/USER_GUIDE.md#issue-profitability) show the result per currency and include it in CSV and Excel exports. Missing costs leave the result blank until you enter them.

## From booking to publication

A bookstore buys a quarter-page ad in three consecutive issues. Enter the order once. Each placement keeps its agreed price and has its own production status. If the second issue runs late, the team can see which deadline slipped without changing the other two bookings.

| Stage | What the team can do |
| --- | --- |
| **Plan** | Set publication formats, schedules and deadlines. Preview issue dates before adding them to the calendar. |
| **Sell** | Choose ad sizes and rates, attach artwork and book one or more issues per order. |
| **Design** | Reuse page masters, fonts and logos. Import a PDF page, edit text and images, and link artwork to a booking. |
| **Proof** | Check for missing placements, overlapping frames and text overflow. Download a single-page proof before approving the issue. |
| **Publish** | Export a saved layout, retain previous PDFs and record the actual publication date separately. |
| **Review** | Compare scheduled and actual dates, inspect sales by issue or salesperson, and download reports in CSV or Excel (.xlsx). |

![Reserve space in the layout editor using a map of available pages](docs/en/images/booking.png)

## Quick start

This beta lives on the `dev` branch. For an existing installation, [back up your data before upgrading](docs/en/OPERATIONS.md#upgrading-to-v2-beta).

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
4. Add a customer, create an order and select the issue. Confirm the order to make its placements available for reservation.
5. Open **Layout and PDF**, choose **Reserve space**, select the ad and page, then save a version. Mark materials ready when they arrive. Follow the [proofing and approval steps](docs/en/USER_GUIDE.md#layout-and-pdf) to export the issue.

## Before you deploy

- **Payments are simulated.** The ledger tracks allocations, refunds and reversals. PressDesk does not charge customers.
- **PDF output is RGB.** Confirm the printer’s requirements for PDF/X, CMYK and color profiles. Imported scans remain images. Text extraction does not include OCR.
- **The local setup uses HTTP.** Keep the local setup private. [Back up the database and files together](docs/en/OPERATIONS.md#backups).

## Inside the repository

| Directory | Contents |
| --- | --- |
| [`backend/`](backend/) | Go service, PostgreSQL migrations, file storage and Chromium PDF rendering |
| [`frontend/`](frontend/) | Vue 3, TypeScript, Vite and Playwright browser tests |
| [`api/`](api/) | TypeSpec definitions used to generate OpenAPI and client types |
| [`docs/en/`](docs/en/) | User guide, startup instructions and backups |

## License

PressDesk is dedicated to the public domain under [The Unlicense](LICENSE).
