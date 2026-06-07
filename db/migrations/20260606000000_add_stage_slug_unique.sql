-- +goose Up
ALTER TABLE competition_stages
    ADD CONSTRAINT uq_stages_competition_slug UNIQUE (competition_id, slug);

-- +goose Down
ALTER TABLE competition_stages
    DROP CONSTRAINT uq_stages_competition_slug;
