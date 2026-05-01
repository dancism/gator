-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY,
    created_at timestamp,
    updated_at timestamp,
    name varchar(100) NOT NULL
);
CREATE TABLE feeds (
    id uuid PRIMARY KEY,
    created_at timestamp,
    updated_at timestamp,
    name varchar(100) NOT NULL,
    url varchar(255) NOT NULL UNIQUE,
    user_id uuid REFERENCES users (id) ON DELETE CASCADE
);
-- +goose Down
DROP TABLE feeds;
DROP TABLE users;