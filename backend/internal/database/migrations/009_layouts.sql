-- +goose Up
ALTER TABLE pressdesk.issue_history DROP CONSTRAINT issue_history_issue_id_status_key;
CREATE TABLE pressdesk.layouts (
 issue_id uuid NOT NULL REFERENCES pressdesk.issues,
 version integer NOT NULL CHECK(version>0),
 document jsonb NOT NULL CHECK(jsonb_typeof(document)='object'),
 resolved jsonb NOT NULL CHECK(jsonb_typeof(resolved)='object'),
 actor uuid NOT NULL REFERENCES pressdesk.users,
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(issue_id,version)
);
CREATE TABLE pressdesk.issue_exports (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 issue_id uuid NOT NULL,
 layout_version integer NOT NULL,
 storage_key text NOT NULL UNIQUE,
 sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),
 size bigint NOT NULL CHECK(size>0),
 pages integer NOT NULL CHECK(pages>0),
 renderer text NOT NULL,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(issue_id,layout_version) REFERENCES pressdesk.layouts(issue_id,version)
);
CREATE INDEX issue_exports_history ON pressdesk.issue_exports(issue_id,created DESC);
