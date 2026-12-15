
-- +goose Up
CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL 
);

-- -goose Down
DROP TABLE users;