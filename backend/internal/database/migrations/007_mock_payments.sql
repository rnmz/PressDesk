-- +goose Up
ALTER TABLE pressdesk.roles DROP CONSTRAINT roles_permissions_check;
ALTER TABLE pressdesk.roles ADD CONSTRAINT roles_permissions_check CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read','issues.manage','customers.read','customers.manage','catalog.read','blocks.manage','tariffs.manage','orders.read','orders.manage','payments.read','payments.manage']::text[]);
UPDATE pressdesk.roles SET permissions=permissions||ARRAY['payments.read','payments.manage'],version=version+1 WHERE permissions @> ARRAY['users.manage','roles.manage'];
CREATE TABLE pressdesk.payments (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 order_id uuid NOT NULL REFERENCES pressdesk.orders,
 request_id uuid NOT NULL UNIQUE,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 amount bigint NOT NULL CHECK(amount>0),
 currency text NOT NULL CHECK(currency ~ '^[A-Z]{3}$'),
 scale smallint NOT NULL CHECK(scale BETWEEN 0 AND 6),
 method text NOT NULL CHECK(method IN('cash','card','bank')),
 created timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE pressdesk.payment_events (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 payment_id uuid NOT NULL REFERENCES pressdesk.payments,
 request_id uuid NOT NULL UNIQUE,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 kind text NOT NULL CHECK(kind IN('allocate','release','refund','reverse')),
 amount bigint NOT NULL CHECK(amount>0),
 target text NOT NULL CHECK(target IN('order','ad','appearance','')),
 target_id uuid,
 reason text NOT NULL CHECK(length(reason)<=500),
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK((kind='allocate' AND target<>'' AND target_id IS NOT NULL) OR
       (kind='release' AND target='' AND target_id IS NOT NULL) OR
       (kind IN('refund','reverse') AND target='' AND target_id IS NULL AND length(trim(reason))>0))
);
CREATE INDEX payment_order ON pressdesk.payments(order_id,created,id);
CREATE INDEX payment_event_order ON pressdesk.payment_events(payment_id,created,id);
CREATE TABLE pressdesk.payment_commands (
 request_id uuid PRIMARY KEY,
 actor uuid NOT NULL REFERENCES pressdesk.users,
 payload jsonb NOT NULL,
 payment_id uuid NOT NULL REFERENCES pressdesk.payments
);
-- +goose Down
DROP TABLE pressdesk.payment_commands,pressdesk.payment_events,pressdesk.payments;
UPDATE pressdesk.roles SET permissions=array_remove(array_remove(permissions,'payments.read'),'payments.manage'),version=version+1;
ALTER TABLE pressdesk.roles DROP CONSTRAINT roles_permissions_check;
ALTER TABLE pressdesk.roles ADD CONSTRAINT roles_permissions_check CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read','issues.manage','customers.read','customers.manage','catalog.read','blocks.manage','tariffs.manage','orders.read','orders.manage']::text[]);
