-- name: CreateSession :exec
INSERT INTO Sessions (id, user_id)
VALUES ($1, $2);

-- name: GetSessionByID :one
SELECT *
FROM Sessions
WHERE id = $1;

-- name: DeleteSessionByID :exec
DELETE FROM Sessions
WHERE id = $1;

-- name: DeleteSessionsByUserID :exec
DELETE FROM Sessions
WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM Sessions
WHERE expires_at < NOW();
