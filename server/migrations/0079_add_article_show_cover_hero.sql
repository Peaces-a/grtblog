-- +goose Up
ALTER TABLE article
    ADD COLUMN IF NOT EXISTS show_cover_hero boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE article
    DROP COLUMN IF EXISTS show_cover_hero;
