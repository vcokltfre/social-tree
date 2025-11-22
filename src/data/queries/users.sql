-- name: CreateUser :one
INSERT INTO Users (id, username, email, avatar_url)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM Users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM Users WHERE username = $1;

-- name: GetUserByEmail :one
SELECT * FROM Users WHERE email = $1;

-- name: UpdateUser :one
UPDATE Users
SET username = $2,
    email = $3,
    avatar_url = $4,
    pronouns = $5,
    about = $6
WHERE id = $1
RETURNING *;

-- name: BanUser :one
UPDATE Users
SET banned = TRUE,
    ban_reason = $2
WHERE id = $1
RETURNING *;

-- name: UnbanUser :one
UPDATE Users
SET banned = FALSE,
    ban_reason = NULL
WHERE id = $1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM Users WHERE id = $1;
