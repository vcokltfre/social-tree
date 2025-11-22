-- name: CreatePost :exec
INSERT INTO Posts (id, parent, author_id, content)
VALUES ($1, $2, $3, $4);

-- name: GetPostByID :one
SELECT *
FROM Posts
WHERE id = $1;

-- name: DeletePostByID :exec
DELETE FROM Posts
WHERE id = $1;

-- name: GetChildPosts :many
SELECT *
FROM Posts
WHERE parent = $1
ORDER BY created_at ASC
LIMIT $2 OFFSET $3;

-- name: CountPosts :one
SELECT COUNT(*)
FROM Posts;

-- name: CreateRootPost :exec
INSERT INTO Posts (id, content)
VALUES ($1, $2);

-- name: GetRootPost :one
SELECT *
FROM Posts
WHERE parent IS NULL;
