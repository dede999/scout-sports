-- +goose Up

CREATE TABLE athlete_season_stats (
    athlete_id     uuid    NOT NULL REFERENCES athletes(id)     ON DELETE CASCADE,
    competition_id uuid    NOT NULL REFERENCES competitions(id)  ON DELETE CASCADE,
    season         integer NOT NULL,
    goals          integer NOT NULL DEFAULT 0,
    assists        integer NOT NULL DEFAULT 0,
    own_goals      integer NOT NULL DEFAULT 0,
    penalty_goals  integer NOT NULL DEFAULT 0,
    yellow_cards   integer NOT NULL DEFAULT 0,
    red_cards      integer NOT NULL DEFAULT 0,
    matches_played integer NOT NULL DEFAULT 0,
    updated_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (athlete_id, competition_id, season)
);

-- Index for top-scorers query: competition + season, sorted by goals desc
CREATE INDEX idx_ath_stats_comp_season ON athlete_season_stats (competition_id, season, goals DESC);

-- Track whether events have been fetched for a match (prevents re-fetching on re-run)
ALTER TABLE matches ADD COLUMN IF NOT EXISTS events_fetched boolean NOT NULL DEFAULT false;

-- +goose Down

DROP TABLE IF EXISTS athlete_season_stats;
ALTER TABLE matches DROP COLUMN IF EXISTS events_fetched;
