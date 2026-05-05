-- +goose Up
CREATE TABLE feed_follows (
    id uuid PRIMARY KEY,
    created_at timestamp,
    updated_at timestamp,
    user_id uuid REFERENCES users (id) ON DELETE CASCADE,
    feed_id uuid REFERENCES feeds (id) ON DELETE CASCADE,
    UNIQUE (user_id, feed_id)
);
-- +goose Down
DROP TABLE feed_follows;