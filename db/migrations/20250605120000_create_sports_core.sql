-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

CREATE TABLE sports (
    id     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug   TEXT NOT NULL UNIQUE,
    name   TEXT NOT NULL,
    config JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE teams (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id     UUID NOT NULL REFERENCES sports(id),
    name         TEXT NOT NULL,
    abbr         CHAR(6) NOT NULL,
    colors       JSONB NOT NULL DEFAULT '{"primary":"#1C2730","secondary":"#E8EAF0"}',
    crest_url    TEXT,
    founded_year INT,
    arena        TEXT,
    external_ids JSONB NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_teams_sport_id    ON teams(sport_id);
CREATE INDEX idx_teams_ext_ids     ON teams USING GIN(external_ids);

CREATE TABLE athletes (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id        UUID NOT NULL REFERENCES sports(id),
    current_team_id UUID REFERENCES teams(id),
    name            TEXT NOT NULL,
    position        TEXT NOT NULL,
    photo_url       TEXT,
    external_ids    JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_athletes_sport_id     ON athletes(sport_id);
CREATE INDEX idx_athletes_team         ON athletes(current_team_id);
CREATE INDEX idx_athletes_name_trgm    ON athletes USING GIN(name gin_trgm_ops);

CREATE TABLE sport_stat_schemas (
    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id              UUID NOT NULL UNIQUE REFERENCES sports(id),
    basic_stats_schema    JSONB NOT NULL DEFAULT '{}',
    advanced_stats_schema JSONB NOT NULL DEFAULT '{}',
    celebration_events    JSONB NOT NULL DEFAULT '{}'
);

CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_teams_updated_at
    BEFORE UPDATE ON teams FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_athletes_updated_at
    BEFORE UPDATE ON athletes FOR EACH ROW EXECUTE FUNCTION update_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_athletes_updated_at ON athletes;
DROP TRIGGER IF EXISTS trg_teams_updated_at ON teams;
DROP FUNCTION IF EXISTS update_updated_at();
DROP TABLE IF EXISTS sport_stat_schemas;
DROP TABLE IF EXISTS athletes;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS sports;
DROP EXTENSION IF EXISTS "pg_trgm";
DROP EXTENSION IF EXISTS "uuid-ossp";
-- +goose StatementEnd
