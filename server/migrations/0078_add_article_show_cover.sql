-- +goose Up
ALTER TABLE article
    ADD COLUMN IF NOT EXISTS show_cover boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE article
    DROP COLUMN IF EXISTS show_cover;
