-- +goose Up
-- stage_transitions.to_stage_id is NOT NULL by default, but we need to allow
-- NULL here to support transitions whose destination competition hasn't been
-- imported yet (e.g. "Brasileirão top 6 → Libertadores" when Libertadores is
-- not yet in the DB). The FK reference is preserved — NULL just means "unknown
-- destination."
-- +goose StatementBegin
ALTER TABLE stage_transitions ALTER COLUMN to_stage_id DROP NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Fails if any transitions have NULL to_stage_id — remove or backfill first.
ALTER TABLE stage_transitions ALTER COLUMN to_stage_id SET NOT NULL;
-- +goose StatementEnd
