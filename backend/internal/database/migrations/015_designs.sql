-- +goose Up
CREATE TABLE pressdesk.designs(
 publication_id uuid NOT NULL REFERENCES pressdesk.publications,
 version int NOT NULL CHECK(version>0),
 settings jsonb NOT NULL,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(publication_id,version)
);
-- +goose Down
DROP TABLE pressdesk.designs;
