-- name: AddFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
-- name: DropFeeds :exec
DELETE FROM feeds;
-- name: GetFeed :one
SELECT *
FROM feeds
WHERE url = $1;
-- name: ListFeeds :many
SELECT *
FROM feeds;