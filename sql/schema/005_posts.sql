-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

CREATE TABLE posts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    title TEXT NOT NULL,
    url TEXT UNIQUE NOT NULL,
    description TEXT,
    published_at TIMESTAMP,
    feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE
);

CREATE INDEX posts_feed_id_idx ON posts (feed_id);

-- +goose Down
-- SQL in section 'Down' is executed when this migration is rolled back

DROP TABLE posts;
