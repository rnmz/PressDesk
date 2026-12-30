# Running PressDesk

[Overview](../../README.md) · [User guide](USER_GUIDE.md)

## Start and stop

Follow the [first-time setup](../../README.md#quick-start) to configure Docker Compose. For subsequent runs, open a terminal in the project folder and run `docker compose up -d`. Open [PressDesk](http://127.0.0.1:5173) and sign in with your existing account.

Use `docker compose ps` to check service status. If the sign-in page does not load, check `docker compose logs web api db`. Keep logs private.

Run `docker compose down` to stop the services. Avoid `-v` because it removes the data volumes.

## Upgrading to v2 beta

1. Ask editors to save their work and stop the running instance. [Back up both volumes](#backups). Keep a copy of the previous release and its configuration.
2. Open the `dev` version in the same Compose project with the same `.env` and volume names. Run `docker compose up -d --build`. PressDesk applies database migrations at startup.
3. Sign in with an existing account. Check an existing issue, an attachment and an exported PDF before resuming work. An unexpected first-time setup screen can mean the app is using an empty database. Check the project and volumes before proceeding.

To roll back, stop the beta and restore the matching pre-upgrade database and files with the previous release.

## Backups

Keep a matching copy of both volumes. The database in `pgdata` holds orders, issue records and layout versions. The files in `pressdeskdata` include uploaded artwork and exported PDFs.

1. Stop the services before copying the volumes.
2. Save both volumes together in a protected location and record the backup date.
3. Restart PressDesk and check that you can open a recent issue.
4. Test recovery on a separate installation. Check an order, its attached artwork and an exported PDF.
