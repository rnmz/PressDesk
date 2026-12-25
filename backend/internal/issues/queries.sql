-- name: Publication :one
SELECT timezone, prefix, pages, active
FROM pressdesk.publications WHERE id=$1;

-- name: Schedule :one
SELECT settings FROM pressdesk.schedules WHERE publication_id=$1;

-- name: Card :one
SELECT to_jsonb(i)::jsonb AS data FROM pressdesk.issue_cards i WHERE id=$1;

-- name: NextNumber :one
SELECT (coalesce(max(number),0)::bigint+1)::bigint AS next_number
FROM pressdesk.issues WHERE publication_id=$1;

-- name: Occupied :many
SELECT to_char(issue_date,'YYYY-MM-DD')::text AS reserved
FROM pressdesk.issues a WHERE a.publication_id=$1 AND a.issue_date BETWEEN $2 AND $3
UNION
SELECT to_char(source_date,'YYYY-MM-DD')::text AS reserved
FROM pressdesk.issues b WHERE b.publication_id=$1 AND b.source_date BETWEEN $2 AND $3;

