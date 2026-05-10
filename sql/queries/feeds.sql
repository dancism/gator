-- name: AddFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
-- name: DropFeeds :exec
DELETE FROM feeds;
-- name: DropFeedFollows :exec
DELETE FROM feed_follows;
-- name: GetFeed :one
SELECT *
FROM feeds
WHERE url = $1;
-- name: GetFeedFollowsForUser :many
SELECT *
FROM feed_follows
    INNER JOIN feeds ON feed_follows.feed_id = feeds.id
    INNER JOIN users ON feed_follows.user_id = users.id
WHERE feed_follows.user_id = $1;
-- name: ListFeeds :many
SELECT *
FROM feeds;
-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)
SELECT inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
    INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id
    INNER JOIN users ON inserted_feed_follow.user_id = users.id;
-- name: UnfollowFeed :exec
DELETE FROM feed_follows
WHERE feed_follows.user_id = $1
    AND feed_follows.feed_id = $2;
-- name: MarkFeedFetched :exec
UPDATE feeds
SET updated_at = $2,
    last_fetched_at = $2
WHERE id = $1;
-- name: GetNextFeedToFetch :one
SELECT *
FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST;