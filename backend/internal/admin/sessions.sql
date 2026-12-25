-- name: Create :exec
INSERT INTO pressdesk.sessions (digest,user_id) VALUES ($1,$2);

-- name: EndSession :exec
DELETE FROM pressdesk.sessions WHERE digest=$1;

-- name: Revoke :exec
DELETE FROM pressdesk.sessions WHERE user_id=$1;

-- name: Prune :exec
DELETE FROM pressdesk.sessions WHERE expires_at<=now();

-- name: Identify :one
SELECT user_id FROM pressdesk.sessions WHERE digest=$1 AND expires_at>now();
