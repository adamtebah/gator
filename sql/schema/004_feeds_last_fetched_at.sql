-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

ALTER TABLE feeds ADD COLUMN last_fetched_at TIMESTAMP;

-- +goose Down
-- SQL in section 'Down' is executed when this migration is rolled back

ALTER TABLE feeds DROP COLUMN last_fetched_at;
