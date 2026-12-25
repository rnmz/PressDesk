-- +goose Up
CREATE TABLE pressdesk.roles (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 name text NOT NULL CHECK(length(trim(name)) BETWEEN 1 AND 80),
 permissions text[] NOT NULL CHECK(permissions <@ ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read']::text[]),
 version integer NOT NULL DEFAULT 1
);
CREATE UNIQUE INDEX role_name ON pressdesk.roles(lower(name));
INSERT INTO pressdesk.roles(name,permissions) VALUES
 ('Администратор',ARRAY['users.manage','roles.manage','publications.read','publications.manage','audit.read']),
 ('Оператор',ARRAY['publications.read']),('Редактор',ARRAY['publications.read']),('Наблюдатель',ARRAY['publications.read']);
CREATE TABLE pressdesk.users (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 name text NOT NULL CHECK(length(trim(name)) BETWEEN 1 AND 80),
 email text NOT NULL UNIQUE CHECK(lower(email)=email AND length(email) BETWEEN 3 AND 254),
 password_hash text NOT NULL, failures integer NOT NULL DEFAULT 0, blocked_until timestamptz,
 active boolean NOT NULL DEFAULT true,
 version integer NOT NULL DEFAULT 1
);
CREATE TABLE pressdesk.user_roles (
 user_id uuid REFERENCES pressdesk.users,
 role_id uuid REFERENCES pressdesk.roles,
 PRIMARY KEY(user_id,role_id)
);
CREATE TABLE pressdesk.sessions (
 digest bytea PRIMARY KEY,
 user_id uuid NOT NULL REFERENCES pressdesk.users,
 expires_at timestamptz NOT NULL DEFAULT now()+interval '8 hours'
);
CREATE INDEX session_expiry ON pressdesk.sessions(expires_at);
CREATE TABLE pressdesk.publications (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 name text NOT NULL CHECK(length(trim(name)) BETWEEN 1 AND 80),
 description text NOT NULL CHECK(length(description)<=1500),
 active boolean NOT NULL,
 currency text NOT NULL CHECK(currency ~ '^[A-Z]{3}$'),
 timezone text NOT NULL,
 width integer NOT NULL CHECK(width BETWEEN 50 AND 2000),
 height integer NOT NULL CHECK(height BETWEEN 50 AND 2000),
 margin integer NOT NULL CHECK(margin>=0 AND margin*2 < least(width,height)),
 pages integer NOT NULL CHECK(pages BETWEEN 1 AND 1000),
 bleed integer NOT NULL CHECK(bleed BETWEEN 0 AND 30),
 prefix text NOT NULL CHECK(length(prefix)<=16),
 version integer NOT NULL DEFAULT 1
);
CREATE UNIQUE INDEX publication_name ON pressdesk.publications(lower(name));
CREATE TABLE pressdesk.audit (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 actor uuid NOT NULL REFERENCES pressdesk.users,
 action text NOT NULL,
 entity uuid NOT NULL,
 request_id text NOT NULL,
 changes jsonb NOT NULL
);
CREATE INDEX audit_order ON pressdesk.audit(occurred_at DESC,id DESC);
CREATE VIEW pressdesk.members AS SELECT u.id,u.name,u.email,u.active,u.version,
 ARRAY(SELECT role_id FROM pressdesk.user_roles WHERE user_id=u.id ORDER BY role_id) AS roles,
 ARRAY(SELECT DISTINCT unnest(r.permissions) FROM pressdesk.user_roles ur JOIN pressdesk.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id) AS permissions
 FROM pressdesk.users u;
