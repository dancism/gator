-- +goose Up
CREATE TABLE posts (
    id uuid PRIMARY KEY,
    created_at timestamp,
    updated_at timestamp,
    title varchar(255),
    url varchar(255) NOT NULL UNIQUE,
    description text,
    published_at timestamp,
    feed_id uuid REFERENCES feeds (id) ON DELETE CASCADE
);
-- +goose Down
DROP TABLE posts;