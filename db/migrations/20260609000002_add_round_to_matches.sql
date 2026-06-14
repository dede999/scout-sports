-- +goose Up
ALTER TABLE matches ADD COLUMN IF NOT EXISTS round TEXT;

-- +goose Down
ALTER TABLE matches DROP COLUMN IF EXISTS round;
