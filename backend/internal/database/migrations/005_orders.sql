-- +goose Up
ALTER TABLE pressdesk.roles DROP CONSTRAINT roles_permissions_check;
ALTER TABLE pressdesk.roles ADD CONSTRAINT roles_permissions_check CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read','issues.manage','customers.read','customers.manage','catalog.read','blocks.manage','tariffs.manage','orders.read','orders.manage']::text[]);
UPDATE pressdesk.roles SET permissions=permissions||ARRAY['orders.read','orders.manage'],version=version+1 WHERE permissions @> ARRAY['users.manage','roles.manage'];
CREATE SEQUENCE pressdesk.order_numbers;
CREATE TABLE pressdesk.orders(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 number text UNIQUE NOT NULL,
 customer_id uuid NOT NULL REFERENCES pressdesk.customers,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 status text NOT NULL DEFAULT 'draft' CHECK(status IN('draft','awaiting_confirmation','confirmed','in_progress','completed','cancelled')),
 notes text NOT NULL CHECK(length(notes)<=4000),
 version int NOT NULL DEFAULT 1
);
CREATE TABLE pressdesk.ads(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 order_id uuid NOT NULL REFERENCES pressdesk.orders,
 kind text NOT NULL CHECK(kind IN('paid','free')),
 headline text NOT NULL CHECK(length(trim(headline)) BETWEEN 1 AND 160),
 body text NOT NULL CHECK(length(body)<=8000),
 contacts text NOT NULL CHECK(length(contacts)<=1000),
 category text NOT NULL CHECK(length(category)<=80),
 free_reason text NOT NULL CHECK(kind='paid' OR length(trim(free_reason)) BETWEEN 1 AND 500),
 notes text NOT NULL CHECK(length(notes)<=3000),
 publication_id uuid NOT NULL REFERENCES pressdesk.publications,
 block_id uuid NOT NULL REFERENCES pressdesk.blocks,
 block_code text NOT NULL,block_name text NOT NULL,width int NOT NULL,height int NOT NULL,
 amount bigint NOT NULL CHECK(amount>=0),currency text NOT NULL,scale smallint NOT NULL,
 version int NOT NULL DEFAULT 1
);
CREATE TABLE pressdesk.ad_issues(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 ad_id uuid NOT NULL REFERENCES pressdesk.ads,
 issue_id uuid NOT NULL REFERENCES pressdesk.issues,
 status text NOT NULL DEFAULT 'planned' CHECK(status IN('planned','prepared','placed','proofed','cancelled','moved','published')),version int NOT NULL DEFAULT 1,
 amount bigint NOT NULL CHECK(amount>=0),currency text NOT NULL CHECK(currency ~ '^[A-Z]{3}$'),scale smallint NOT NULL CHECK(scale BETWEEN 0 AND 6),
 tariff_id uuid REFERENCES pressdesk.tariffs,tariff_effective date,tariff_revision int NOT NULL DEFAULT 0 CHECK(tariff_revision>=0),
 block_code text NOT NULL,block_name text NOT NULL,width int NOT NULL,height int NOT NULL,
 UNIQUE(ad_id,issue_id)
);
CREATE TABLE pressdesk.order_status_history(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),order_id uuid NOT NULL REFERENCES pressdesk.orders,
 actor uuid NOT NULL REFERENCES pressdesk.users,previous text NOT NULL,next text NOT NULL,reason text NOT NULL,
 created timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE pressdesk.ad_issue_history(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),appearance_id uuid NOT NULL REFERENCES pressdesk.ad_issues,
 actor uuid NOT NULL REFERENCES pressdesk.users,previous text NOT NULL,next text NOT NULL,reason text NOT NULL,
 created timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX order_recent ON pressdesk.orders(created DESC,id DESC);
CREATE INDEX ad_order ON pressdesk.ads(order_id);
CREATE INDEX ad_issue_order ON pressdesk.ad_issues(issue_id);
CREATE VIEW pressdesk.order_cards AS
 SELECT o.id,o.version,o.number,o.customer_id AS "customerId",c.name AS customer,o.created,u.name AS operator,o.status,o.notes,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('currency',currency,'amount',total::text,'scale',scale)) FROM
  (SELECT ai.currency,ai.scale,sum(ai.amount) AS total FROM pressdesk.ad_issues ai JOIN pressdesk.ads d ON d.id=ai.ad_id WHERE d.order_id=o.id GROUP BY ai.currency,ai.scale) m),'[]') AS "currencyTotals",
 COALESCE((SELECT jsonb_agg(jsonb_build_object('currency',currency,'amount',total::text,'scale',scale)) FROM
  (SELECT ai.currency,ai.scale,sum(ai.amount) AS total FROM pressdesk.ad_issues ai JOIN pressdesk.ads d ON d.id=ai.ad_id WHERE d.order_id=o.id AND d.kind='paid' GROUP BY ai.currency,ai.scale) m),'[]') AS gross,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id) FROM pressdesk.order_status_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.order_id=o.id),'[]') AS history,
 COALESCE((SELECT jsonb_agg(a.card ORDER BY a.headline) FROM (
  SELECT d.headline,jsonb_build_object('adId',d.id,'kind',d.kind,'headline',d.headline,'body',d.body,'contacts',d.contacts,'category',d.category,'notes',d.notes,'publication',p.name,'publicationId',d.publication_id,'blockId',d.block_id,'block',d.block_name,'width',d.width,'height',d.height,
  'amount',(SELECT COALESCE(sum(ai.amount),0)::text FROM pressdesk.ad_issues ai WHERE ai.ad_id=d.id),'currency',d.currency,'scale',d.scale,'freeReason',d.free_reason,
  'issues',(SELECT COALESCE(jsonb_agg(jsonb_build_object('id',i.id,'appearanceId',ai.id,'date',i.issue_date,'number',i.number,'prefix',i.prefix,'status',ai.status,'issueStatus',i.status,'version',ai.version,'amount',ai.amount::text,'currency',ai.currency,'scale',ai.scale,'tariffEffective',coalesce(to_char(ai.tariff_effective,'YYYY-MM-DD'),''),'tariffRevision',ai.tariff_revision,'history',(SELECT coalesce(jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id),'[]') FROM pressdesk.ad_issue_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.appearance_id=ai.id))),'[]')
  FROM pressdesk.ad_issues ai JOIN pressdesk.issues i ON i.id=ai.issue_id WHERE ai.ad_id=d.id)) AS card
  FROM pressdesk.ads d JOIN pressdesk.publications p ON p.id=d.publication_id WHERE d.order_id=o.id
 ) a),'[]') AS ads
 FROM pressdesk.orders o JOIN pressdesk.customers c ON c.id=o.customer_id JOIN pressdesk.users u ON u.id=o.actor;
-- +goose Down
DROP VIEW pressdesk.order_cards;
DROP TABLE pressdesk.ad_issue_history,pressdesk.order_status_history,pressdesk.ad_issues,pressdesk.ads,pressdesk.orders;
DROP SEQUENCE pressdesk.order_numbers;
UPDATE pressdesk.roles SET permissions=array_remove(array_remove(permissions,'orders.read'),'orders.manage'),version=version+1;
ALTER TABLE pressdesk.roles DROP CONSTRAINT roles_permissions_check;
ALTER TABLE pressdesk.roles ADD CONSTRAINT roles_permissions_check CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read','issues.manage','customers.read','customers.manage','catalog.read','blocks.manage','tariffs.manage']::text[]);
