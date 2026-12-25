-- +goose Up
ALTER TABLE pressdesk.roles DROP CONSTRAINT roles_permissions_check;
ALTER TABLE pressdesk.roles ADD CONSTRAINT roles_permissions_check CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read','issues.manage','customers.read','customers.manage','catalog.read','blocks.manage','tariffs.manage']::text[]);
UPDATE pressdesk.roles SET permissions=permissions||ARRAY['customers.read','customers.manage','catalog.read','blocks.manage','tariffs.manage'],version=version+1
WHERE permissions @> ARRAY['users.manage','roles.manage'];

CREATE TABLE pressdesk.customers(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 kind text NOT NULL CHECK(kind IN ('person','organization')),
 name text NOT NULL CHECK(length(trim(name)) BETWEEN 1 AND 160),
 legal_name text NOT NULL CHECK(length(legal_name)<=240),
 phone text NOT NULL CHECK(length(phone)<=40),
 email text NOT NULL CHECK(length(email)<=254),
 address text NOT NULL CHECK(length(address)<=500),
 tax_id text NOT NULL CHECK(length(tax_id)<=64),
 registration text NOT NULL CHECK(length(registration)<=64),
 notes text NOT NULL CHECK(length(notes)<=3000),
 tags text[] NOT NULL CHECK(cardinality(tags)<=20),
 active boolean NOT NULL,
 version int NOT NULL DEFAULT 1,
 sort_name text NOT NULL,
 search_text text NOT NULL,
 digits text NOT NULL,
 match_keys text[] NOT NULL
);
CREATE INDEX customers_sort ON pressdesk.customers(sort_name,id);
CREATE INDEX customers_match ON pressdesk.customers USING gin(match_keys);
CREATE VIEW pressdesk.customer_cards AS
 SELECT id,kind,name,legal_name AS "legalName",phone,email,address,tax_id AS "taxId",registration,notes,tags,active,version FROM pressdesk.customers;

CREATE TABLE pressdesk.blocks(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 publication_id uuid NOT NULL REFERENCES pressdesk.publications,
 code text NOT NULL CHECK(length(trim(code)) BETWEEN 1 AND 32),
 name text NOT NULL CHECK(length(trim(name)) BETWEEN 1 AND 120),
 description text NOT NULL CHECK(length(description)<=1500),
 width int NOT NULL CHECK(width BETWEEN 1 AND 2000),
 height int NOT NULL CHECK(height BETWEEN 1 AND 2000),
 starts date NOT NULL,
 ends date CHECK(ends>=starts),
 active boolean NOT NULL,
 version int NOT NULL DEFAULT 1,
 search_text text NOT NULL,
 UNIQUE(publication_id,code)
);
CREATE VIEW pressdesk.block_cards AS
 SELECT id,publication_id AS "publicationId",code,name,description,width,height,starts AS "start",coalesce(to_char(ends,'YYYY-MM-DD'),'') AS "end",active,version FROM pressdesk.blocks;

CREATE TABLE pressdesk.tariffs(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 block_id uuid NOT NULL REFERENCES pressdesk.blocks,
 revision int NOT NULL CHECK(revision>0),
 effective date NOT NULL,
 minor bigint NOT NULL CHECK(minor>0),
 currency text NOT NULL CHECK(currency ~ '^[A-Z]{3}$'),
 scale smallint NOT NULL CHECK(scale BETWEEN 0 AND 6),
 reason text NOT NULL CHECK(length(trim(reason)) BETWEEN 1 AND 500),
 actor uuid NOT NULL REFERENCES pressdesk.users,
 author text NOT NULL,
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 code text NOT NULL,
 name text NOT NULL,
 width int NOT NULL CHECK(width>0),
 height int NOT NULL CHECK(height>0),
 UNIQUE(block_id,revision)
);
CREATE INDEX tariff_lookup ON pressdesk.tariffs(block_id,currency,effective DESC,revision DESC);
CREATE VIEW pressdesk.tariff_cards AS
 SELECT id,block_id AS "blockId",revision,effective,currency,reason,author,created,code,name,width,height,
 CASE WHEN scale=0 THEN minor::text
 ELSE left(digits,-scale)||'.'||right(digits,scale) END AS amount
 FROM (SELECT t.*,lpad(minor::text,greatest(length(minor::text),scale+1),'0') AS digits FROM pressdesk.tariffs t) v;
