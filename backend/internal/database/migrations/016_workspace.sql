-- +goose Up
CREATE TABLE pressdesk.issue_costs (
 issue_id uuid REFERENCES pressdesk.issues ON DELETE CASCADE,
 currency text NOT NULL, scale smallint NOT NULL,
 amount bigint NOT NULL CHECK(amount>=0),
 version integer NOT NULL, actor uuid NOT NULL REFERENCES pressdesk.users,
 PRIMARY KEY(issue_id,currency,scale)
);
CREATE TABLE pressdesk.layout_drafts (
 issue_id uuid REFERENCES pressdesk.issues ON DELETE CASCADE,
 actor uuid REFERENCES pressdesk.users ON DELETE CASCADE,
 base integer NOT NULL, revision integer NOT NULL, document jsonb,
 updated timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(issue_id,actor)
);
-- +goose Down
DROP TABLE pressdesk.layout_drafts;
DROP TABLE pressdesk.issue_costs;
