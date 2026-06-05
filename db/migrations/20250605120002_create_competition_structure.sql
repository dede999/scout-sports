-- +goose Up
-- +goose StatementBegin
CREATE TABLE stage_transitions (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_stage_id   UUID NOT NULL REFERENCES competition_stages(id),
    to_stage_id     UUID NOT NULL REFERENCES competition_stages(id),
    selector_type   TEXT NOT NULL CHECK (selector_type IN (
                        'top_n','bottom_n','rank_range',
                        'wild_card','play_in_winner','play_in_loser'
                    )),
    selector_config JSONB NOT NULL DEFAULT '{}',
    bracket_zone    TEXT,
    wc_priority     INT,
    slot_type       TEXT NOT NULL DEFAULT 'direct'
                        CHECK (slot_type IN ('direct','play_in','wild_card','qualifying')),
    outcome_label   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_transitions_from ON stage_transitions(from_stage_id);
CREATE INDEX idx_transitions_to   ON stage_transitions(to_stage_id);

CREATE TABLE slot_inheritance_rules (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transition_id       UUID NOT NULL REFERENCES stage_transitions(id),
    inheritance_method  TEXT NOT NULL CHECK (inheritance_method IN (
                            'next_in_source','coefficient_based'
                        )),
    config              JSONB NOT NULL DEFAULT '{}',
    priority            INT NOT NULL DEFAULT 1
);
CREATE INDEX idx_slot_inheritance_transition ON slot_inheritance_rules(transition_id);

CREATE TABLE bracket_configs (
    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stage_id              UUID NOT NULL UNIQUE REFERENCES competition_stages(id),
    bracket_type          TEXT NOT NULL CHECK (bracket_type IN (
                              'seed_global','divisional_parallel','fixed','re_seed'
                          )),
    home_advantage_method TEXT NOT NULL DEFAULT 'higher_seed'
                              CHECK (home_advantage_method IN (
                                  'higher_seed','by_regular_season_record',
                                  'alternating','neutral'
                              )),
    wc_allocation_rule    JSONB,
    series_config         JSONB NOT NULL DEFAULT '{"games_to_win":4,"format":"2_2_1_1_1"}'
);

CREATE TABLE standing_zones (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stage_id      UUID NOT NULL REFERENCES competition_stages(id),
    name          TEXT NOT NULL,
    rank_from     INT NOT NULL,
    rank_to       INT NOT NULL,
    scope         TEXT NOT NULL DEFAULT 'overall'
                      CHECK (scope IN ('overall','group','division','conference')),
    color         TEXT NOT NULL,
    transition_id UUID REFERENCES stage_transitions(id)
);
CREATE INDEX idx_zones_stage ON standing_zones(stage_id);

CREATE TABLE competition_entries (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    competition_id   UUID NOT NULL REFERENCES competitions(id),
    team_id          UUID NOT NULL REFERENCES teams(id),
    season           INT NOT NULL,
    credential       TEXT NOT NULL DEFAULT 'regular',
    path             TEXT,
    parent_entry_id  UUID REFERENCES competition_entries(id),
    stages_completed UUID[],
    entry_stage_id   UUID REFERENCES competition_stages(id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (competition_id, team_id, season)
);
CREATE INDEX idx_entries_competition ON competition_entries(competition_id);
CREATE INDEX idx_entries_team        ON competition_entries(team_id);

CREATE TABLE standings (
    id                   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stage_id             UUID NOT NULL REFERENCES competition_stages(id),
    team_id              UUID NOT NULL REFERENCES teams(id),
    competition_entry_id UUID REFERENCES competition_entries(id),
    rank_overall         INT,
    rank_in_group        INT,
    group_name           TEXT,
    division_name        TEXT,
    conference_name      TEXT,
    seed                 INT,
    played               INT NOT NULL DEFAULT 0,
    wins                 INT NOT NULL DEFAULT 0,
    draws                INT NOT NULL DEFAULT 0,
    losses               INT NOT NULL DEFAULT 0,
    goals_for            INT NOT NULL DEFAULT 0,
    goals_against        INT NOT NULL DEFAULT 0,
    goal_diff            INT GENERATED ALWAYS AS (goals_for - goals_against) STORED,
    points               INT NOT NULL DEFAULT 0,
    form                 TEXT[],
    clinched             BOOLEAN NOT NULL DEFAULT FALSE,
    zone_id              UUID REFERENCES standing_zones(id),
    wc_rank              INT,
    bracket_partition    TEXT,
    home_ice_record      JSONB,
    historical_average   NUMERIC(6,4),
    extra_stats          JSONB NOT NULL DEFAULT '{}',
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (stage_id, team_id)
);
CREATE INDEX idx_standings_stage ON standings(stage_id);
CREATE INDEX idx_standings_team  ON standings(team_id);
CREATE INDEX idx_standings_zone  ON standings(zone_id);
CREATE INDEX idx_standings_rank  ON standings(stage_id, rank_overall);

CREATE TABLE playoff_series (
    id                     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stage_id               UUID NOT NULL REFERENCES competition_stages(id),
    home_team_id           UUID NOT NULL REFERENCES teams(id),
    away_team_id           UUID NOT NULL REFERENCES teams(id),
    wins_home              INT NOT NULL DEFAULT 0,
    wins_away              INT NOT NULL DEFAULT 0,
    games_to_win           INT NOT NULL DEFAULT 4,
    status                 TEXT NOT NULL DEFAULT 'upcoming'
                               CHECK (status IN ('upcoming','active','completed')),
    winner_team_id         UUID REFERENCES teams(id),
    bracket_partition      TEXT,
    bracket_partition_type TEXT CHECK (bracket_partition_type IN (
                               'divisional','conference','league'
                           )),
    round                  INT NOT NULL DEFAULT 1,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_series_stage ON playoff_series(stage_id);
CREATE INDEX idx_series_home  ON playoff_series(home_team_id);
CREATE INDEX idx_series_away  ON playoff_series(away_team_id);

-- Wire series_id FK on matches (column added as plain UUID in prior migration)
ALTER TABLE matches ADD CONSTRAINT fk_matches_series
    FOREIGN KEY (series_id) REFERENCES playoff_series(id);

CREATE TRIGGER trg_playoff_series_updated_at
    BEFORE UPDATE ON playoff_series FOR EACH ROW EXECUTE FUNCTION update_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE matches DROP CONSTRAINT IF EXISTS fk_matches_series;
DROP TRIGGER IF EXISTS trg_playoff_series_updated_at ON playoff_series;
DROP INDEX IF EXISTS idx_series_away;
DROP INDEX IF EXISTS idx_series_home;
DROP INDEX IF EXISTS idx_series_stage;
DROP TABLE IF EXISTS playoff_series;
DROP INDEX IF EXISTS idx_standings_rank;
DROP INDEX IF EXISTS idx_standings_zone;
DROP INDEX IF EXISTS idx_standings_team;
DROP INDEX IF EXISTS idx_standings_stage;
DROP TABLE IF EXISTS standings;
DROP INDEX IF EXISTS idx_entries_team;
DROP INDEX IF EXISTS idx_entries_competition;
DROP TABLE IF EXISTS competition_entries;
DROP INDEX IF EXISTS idx_zones_stage;
DROP TABLE IF EXISTS standing_zones;
DROP TABLE IF EXISTS bracket_configs;
DROP INDEX IF EXISTS idx_slot_inheritance_transition;
DROP TABLE IF EXISTS slot_inheritance_rules;
DROP INDEX IF EXISTS idx_transitions_to;
DROP INDEX IF EXISTS idx_transitions_from;
DROP TABLE IF EXISTS stage_transitions;
-- +goose StatementEnd
