-- +goose Up
-- +goose StatementBegin
CREATE TABLE competitions (
    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id              UUID NOT NULL REFERENCES sports(id),
    name                  TEXT NOT NULL,
    slug                  TEXT NOT NULL,
    season                INT NOT NULL,
    tier                  INT NOT NULL DEFAULT 1,
    country_code          CHAR(3),
    parent_competition_id UUID REFERENCES competitions(id),
    structure_config      JSONB NOT NULL DEFAULT '{}',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(slug, season)
);
CREATE INDEX idx_competitions_sport ON competitions(sport_id);

CREATE TABLE competition_stages (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    competition_id   UUID NOT NULL REFERENCES competitions(id),
    name             TEXT NOT NULL,
    slug             TEXT NOT NULL,
    stage_type       TEXT NOT NULL CHECK (stage_type IN (
                         'league','knockout','two_leg','group',
                         'playoff','play_in','wild_card','qualifying'
                     )),
    "order"          INT NOT NULL DEFAULT 1,
    groups_config    JSONB,
    divisions_config JSONB,
    paths_config     JSONB,
    points_config    JSONB NOT NULL DEFAULT '{"win":3,"draw":1,"loss":0}',
    standings_rule   JSONB NOT NULL DEFAULT '{"tiebreaker_order":["points","wins","gd","gf"]}',
    bye_week_seeds   INT[],
    starts_at        DATE,
    ends_at          DATE,
    status           TEXT NOT NULL DEFAULT 'upcoming'
                         CHECK (status IN ('upcoming','active','completed'))
);
CREATE INDEX idx_stages_competition ON competition_stages(competition_id);

CREATE TABLE matches (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id       UUID NOT NULL REFERENCES sports(id),
    competition_id UUID NOT NULL REFERENCES competitions(id),
    stage_id       UUID NOT NULL REFERENCES competition_stages(id),
    home_team_id   UUID NOT NULL REFERENCES teams(id),
    away_team_id   UUID NOT NULL REFERENCES teams(id),
    scheduled_at   TIMESTAMPTZ NOT NULL,
    status         TEXT NOT NULL DEFAULT 'scheduled'
                       CHECK (status IN (
                           'scheduled','live','halftime',
                           'finished','postponed','cancelled'
                       )),
    score          JSONB NOT NULL DEFAULT '{"home":0,"away":0}',
    clock          JSONB NOT NULL DEFAULT '{}',
    stats          JSONB NOT NULL DEFAULT '{}',
    external_id    TEXT,
    series_id      UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_matches_sport       ON matches(sport_id);
CREATE INDEX idx_matches_competition ON matches(competition_id);
CREATE INDEX idx_matches_stage       ON matches(stage_id);
CREATE INDEX idx_matches_scheduled   ON matches(scheduled_at);
CREATE INDEX idx_matches_home        ON matches(home_team_id);
CREATE INDEX idx_matches_away        ON matches(away_team_id);
CREATE INDEX idx_matches_live        ON matches(status, scheduled_at)
    WHERE status IN ('live','halftime');

CREATE TRIGGER trg_matches_updated_at
    BEFORE UPDATE ON matches FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE match_events (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    match_id       UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    athlete_id     UUID REFERENCES athletes(id),
    team_id        UUID NOT NULL REFERENCES teams(id),
    type           TEXT NOT NULL,
    clock_snapshot JSONB NOT NULL DEFAULT '{}',
    payload        JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_events_match      ON match_events(match_id);
CREATE INDEX idx_events_type       ON match_events(type);
CREATE INDEX idx_events_created_at ON match_events(created_at);
CREATE INDEX idx_events_athlete    ON match_events(athlete_id) WHERE athlete_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_events_athlete;
DROP INDEX IF EXISTS idx_events_created_at;
DROP INDEX IF EXISTS idx_events_type;
DROP INDEX IF EXISTS idx_events_match;
DROP TABLE IF EXISTS match_events;
DROP TRIGGER IF EXISTS trg_matches_updated_at ON matches;
DROP INDEX IF EXISTS idx_matches_live;
DROP INDEX IF EXISTS idx_matches_away;
DROP INDEX IF EXISTS idx_matches_home;
DROP INDEX IF EXISTS idx_matches_scheduled;
DROP INDEX IF EXISTS idx_matches_stage;
DROP INDEX IF EXISTS idx_matches_competition;
DROP INDEX IF EXISTS idx_matches_sport;
DROP TABLE IF EXISTS matches;
DROP INDEX IF EXISTS idx_stages_competition;
DROP TABLE IF EXISTS competition_stages;
DROP INDEX IF EXISTS idx_competitions_sport;
DROP TABLE IF EXISTS competitions;
-- +goose StatementEnd
