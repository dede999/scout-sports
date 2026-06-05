-- +goose Up
-- +goose StatementBegin
CREATE TABLE team_season_stats (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    team_id           UUID NOT NULL REFERENCES teams(id),
    competition_id    UUID NOT NULL REFERENCES competitions(id),
    season            INT NOT NULL,
    finish            TEXT,
    final_rank        INT,
    furthest_stage_id UUID REFERENCES competition_stages(id),
    exit_series_id    UUID REFERENCES playoff_series(id),
    basic_stats       JSONB NOT NULL DEFAULT '{}',
    power_play        JSONB NOT NULL DEFAULT '{}',
    shooting          JSONB NOT NULL DEFAULT '{}',
    advanced          JSONB NOT NULL DEFAULT '{}',
    situational       JSONB NOT NULL DEFAULT '{}',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (team_id, competition_id, season)
);
CREATE INDEX idx_season_stats_team        ON team_season_stats(team_id);
CREATE INDEX idx_season_stats_competition ON team_season_stats(competition_id, season);

CREATE TABLE preseason_odds (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    competition_id UUID NOT NULL REFERENCES competitions(id),
    team_id        UUID NOT NULL REFERENCES teams(id),
    season         INT NOT NULL,
    market         TEXT NOT NULL CHECK (market IN (
                       'stanley_cup','championship','relegation','ou_wins'
                   )),
    odds_open      NUMERIC(8,2),
    odds_current   NUMERIC(8,2),
    ou_line        NUMERIC(5,1),
    aff_link       TEXT,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (competition_id, team_id, season, market)
);
CREATE INDEX idx_preseason_odds_competition ON preseason_odds(competition_id, season);
CREATE INDEX idx_preseason_odds_team        ON preseason_odds(team_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_preseason_odds_team;
DROP INDEX IF EXISTS idx_preseason_odds_competition;
DROP TABLE IF EXISTS preseason_odds;
DROP INDEX IF EXISTS idx_season_stats_competition;
DROP INDEX IF EXISTS idx_season_stats_team;
DROP TABLE IF EXISTS team_season_stats;
-- +goose StatementEnd
