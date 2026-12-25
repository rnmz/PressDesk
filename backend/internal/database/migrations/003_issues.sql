-- +goose Up
ALTER TABLE pressdesk.roles DROP CONSTRAINT roles_permissions_check;
ALTER TABLE pressdesk.roles ADD CONSTRAINT roles_permissions_check CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read','issues.manage']::text[]);
UPDATE pressdesk.roles SET permissions=array_append(permissions,'issues.manage'),version=version+1 WHERE 'publications.manage'=ANY(permissions);

CREATE TABLE pressdesk.schedules(
 publication_id uuid PRIMARY KEY REFERENCES pressdesk.publications,
 version integer NOT NULL CHECK(version>0),
 settings jsonb NOT NULL CHECK(jsonb_typeof(settings)='object')
);
CREATE TYPE pressdesk.stage AS ENUM ('planned','accepting_ads','layout_in_progress','proofing','approved_for_print','exported','published','cancelled','archived');
CREATE TABLE pressdesk.issues(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 publication_id uuid NOT NULL REFERENCES pressdesk.publications,
 issue_date date NOT NULL,
 source_date date,
 number int NOT NULL CHECK(number>0),
 prefix text NOT NULL,
 timezone text NOT NULL,
 pages int NOT NULL CHECK(pages BETWEEN 1 AND 1000),
 intake timestamptz NOT NULL,
 layout timestamptz,
 proof timestamptz,
 status pressdesk.stage NOT NULL DEFAULT 'planned',
 version int NOT NULL DEFAULT 1,
 UNIQUE(publication_id,issue_date),
 UNIQUE(publication_id,source_date),
 UNIQUE(publication_id,number),
 CHECK(layout>=intake AND proof>=coalesce(layout,intake))
);
CREATE TABLE pressdesk.issue_history(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 issue_id uuid NOT NULL REFERENCES pressdesk.issues,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 status pressdesk.stage NOT NULL,
 reason text NOT NULL CHECK(status<>'cancelled' OR length(trim(reason))>0),
 occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(issue_id,status)
);
CREATE VIEW pressdesk.issue_cards AS
 SELECT id,publication_id AS "publicationId",issue_date AS date,number,prefix,timezone,pages,intake,layout,proof,status,version,source_date IS NOT NULL AS generated FROM pressdesk.issues;
