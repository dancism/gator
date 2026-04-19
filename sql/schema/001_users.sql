-- +goose Up
CREATE TABLE users (
     id uuid PRIMARY KEY,
     created_at timestamp,
     updated_at timestamp,
     name varchar(100) NOT NULL
 );

-- +goose Down
DROP TABLE users;
