-- name: Customer :one
SELECT to_jsonb(c)::jsonb AS data FROM pressdesk.customer_cards c WHERE id=$1;

-- name: Matches :many
SELECT to_jsonb(c)::jsonb AS data FROM pressdesk.customer_cards c
JOIN pressdesk.customers s ON c.id=s.id
WHERE s.match_keys && ARRAY(SELECT jsonb_array_elements_text(sqlc.arg(keys)::jsonb)) AND c.id<>sqlc.arg(exclude_id)::uuid
ORDER BY s.active DESC,s.sort_name,s.id LIMIT 8;

-- name: Publication :one
SELECT currency,timezone,active,width,height,margin FROM pressdesk.publications WHERE id=$1;

-- name: Block :one
SELECT to_jsonb(b)::jsonb AS data FROM pressdesk.block_cards b
WHERE b.id=$1 AND b."publicationId"=$2;

-- name: Tariff :one
SELECT to_jsonb(t)::jsonb AS data FROM pressdesk.tariff_cards t WHERE id=$1;

-- name: NewTariff :one
INSERT INTO pressdesk.tariffs(block_id,revision,effective,minor,currency,scale,reason,actor,author,code,name,width,height)
SELECT b.id,coalesce((SELECT max(t.revision) FROM pressdesk.tariffs t WHERE t.block_id=b.id),0)+1,
 sqlc.arg(effective)::date,sqlc.arg(minor)::bigint,sqlc.arg(currency)::text,sqlc.arg(scale)::smallint,sqlc.arg(reason)::text,
 u.id,u.name,b.code,b.name,b.width,b.height
FROM pressdesk.blocks b JOIN pressdesk.users u ON u.id=sqlc.arg(actor)::uuid
WHERE b.id=sqlc.arg(block_id)::uuid RETURNING id;

