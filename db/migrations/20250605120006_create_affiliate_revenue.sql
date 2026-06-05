-- +goose Up
-- +goose StatementBegin
CREATE TABLE affiliate_clicks (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    match_id     UUID REFERENCES matches(id) ON DELETE SET NULL,
    partner      TEXT NOT NULL,
    market       TEXT NOT NULL,
    aff_tag      TEXT NOT NULL UNIQUE,
    converted    BOOLEAN NOT NULL DEFAULT FALSE,
    commission   NUMERIC(10,2),
    clicked_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    converted_at TIMESTAMPTZ
);
CREATE INDEX idx_clicks_user      ON affiliate_clicks(user_id)    WHERE user_id IS NOT NULL;
CREATE INDEX idx_clicks_match     ON affiliate_clicks(match_id)   WHERE match_id IS NOT NULL;
CREATE INDEX idx_clicks_partner   ON affiliate_clicks(partner, clicked_at);
CREATE INDEX idx_clicks_converted ON affiliate_clicks(converted_at) WHERE converted = TRUE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_clicks_converted;
DROP INDEX IF EXISTS idx_clicks_partner;
DROP INDEX IF EXISTS idx_clicks_match;
DROP INDEX IF EXISTS idx_clicks_user;
DROP TABLE IF EXISTS affiliate_clicks;
-- +goose StatementEnd
