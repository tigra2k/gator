-- +goose Up
CREATE TABLE users (
id UUID PRIMARY KEY NOT NULL,
created_at timestamp NOT NULL,
updated_at timestamp NOT NULL,
name VARCHAR(255) NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;
