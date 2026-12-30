# Running PressDesk

[Overview](../../README.md) · [User guide](USER_GUIDE.md)

## Start and stop

Follow the [first-time setup](../../README.md#quick-start) to configure Docker Compose. For subsequent runs, open a terminal in the project folder and run `docker compose up -d`. Open [PressDesk](http://127.0.0.1:5173) and sign in with your existing account.

Use `docker compose ps` to check service status. If the sign-in page does not load, check `docker compose logs web api db`. Keep logs private.

Run `docker compose down` to stop the services. Avoid `-v` because it removes the data volumes.

## Backups

Keep a matching copy of both volumes. The database in `pgdata` holds orders, issue records and layout versions. The files in `pressdeskdata` include uploaded artwork and exported PDFs.

1. Stop the services before copying the volumes.
2. Save both volumes together in a protected location and record the backup date.
3. Restart PressDesk and check that you can open a recent issue.
4. Test recovery on a separate installation. Check an order, its attached artwork and an exported PDF.
