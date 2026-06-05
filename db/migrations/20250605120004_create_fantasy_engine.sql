-- +goose Up
-- +goose StatementBegin
CREATE TABLE fantasy_leagues (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name           TEXT NOT NULL,
    sport_id       UUID NOT NULL REFERENCES sports(id),
    competition_id UUID REFERENCES competitions(id),
    season         INT NOT NULL,
    format         TEXT NOT NULL CHECK (format IN (
                       'h2h_weekly','roto','total_pts','dynasty'
                   )),
    draft_type     TEXT NOT NULL DEFAULT 'snake'
                       CHECK (draft_type IN ('snake','auction','keeper')),
    max_teams      INT NOT NULL DEFAULT 10,
    scoring_rules  JSONB NOT NULL DEFAULT '{}',
    roster_slots   JSONB NOT NULL DEFAULT '{}',
    schedule       JSONB NOT NULL DEFAULT '{}',
    waiver_type    TEXT NOT NULL DEFAULT 'waivers'
                       CHECK (waiver_type IN ('waivers','faab','free_agent')),
    keeper_count   INT NOT NULL DEFAULT 0,
    is_public      BOOLEAN NOT NULL DEFAULT FALSE,
    status         TEXT NOT NULL DEFAULT 'setup'
                       CHECK (status IN ('setup','draft','active','completed')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_fantasy_leagues_sport ON fantasy_leagues(sport_id);

CREATE TABLE fantasy_teams (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    league_id      UUID NOT NULL REFERENCES fantasy_leagues(id) ON DELETE CASCADE,
    owner_id       UUID NOT NULL,
    name           TEXT NOT NULL,
    colors         JSONB NOT NULL DEFAULT '{"primary":"#FACC15","secondary":"#0E1117"}',
    faab_budget    NUMERIC(8,2) NOT NULL DEFAULT 100.00,
    season         INT NOT NULL,
    wins           INT NOT NULL DEFAULT 0,
    losses         INT NOT NULL DEFAULT 0,
    ties           INT NOT NULL DEFAULT 0,
    points_for     NUMERIC(10,2) NOT NULL DEFAULT 0,
    points_against NUMERIC(10,2) NOT NULL DEFAULT 0,
    seed           INT,
    clinched       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (league_id, owner_id, season)
);
CREATE INDEX idx_fantasy_teams_league ON fantasy_teams(league_id);
CREATE INDEX idx_fantasy_teams_owner  ON fantasy_teams(owner_id);

CREATE TABLE fantasy_rosters (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    fantasy_team_id UUID NOT NULL REFERENCES fantasy_teams(id) ON DELETE CASCADE,
    athlete_id      UUID NOT NULL REFERENCES athletes(id),
    slot            TEXT NOT NULL,
    acquired_via    TEXT NOT NULL DEFAULT 'draft'
                        CHECK (acquired_via IN ('draft','waiver','trade','free_agent')),
    acquired_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    keeper_round    INT,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (fantasy_team_id, athlete_id)
);
CREATE INDEX idx_rosters_team    ON fantasy_rosters(fantasy_team_id);
CREATE INDEX idx_rosters_athlete ON fantasy_rosters(athlete_id);

-- Calculada exclusivamente pelo fantasy worker — nunca on-the-fly.
CREATE TABLE fantasy_scores (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    fantasy_team_id UUID NOT NULL REFERENCES fantasy_teams(id) ON DELETE CASCADE,
    athlete_id      UUID NOT NULL REFERENCES athletes(id),
    match_id        UUID REFERENCES matches(id),
    week            INT NOT NULL,
    season          INT NOT NULL,
    points          NUMERIC(8,2) NOT NULL DEFAULT 0,
    breakdown       JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (fantasy_team_id, athlete_id, week, season)
);
CREATE INDEX idx_fantasy_scores_team    ON fantasy_scores(fantasy_team_id, week, season);
CREATE INDEX idx_fantasy_scores_athlete ON fantasy_scores(athlete_id);
CREATE INDEX idx_fantasy_scores_match   ON fantasy_scores(match_id) WHERE match_id IS NOT NULL;

CREATE TRIGGER trg_fantasy_leagues_updated_at
    BEFORE UPDATE ON fantasy_leagues FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_fantasy_teams_updated_at
    BEFORE UPDATE ON fantasy_teams FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_fantasy_scores_updated_at
    BEFORE UPDATE ON fantasy_scores FOR EACH ROW EXECUTE FUNCTION update_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_fantasy_scores_updated_at  ON fantasy_scores;
DROP TRIGGER IF EXISTS trg_fantasy_teams_updated_at   ON fantasy_teams;
DROP TRIGGER IF EXISTS trg_fantasy_leagues_updated_at ON fantasy_leagues;
DROP INDEX IF EXISTS idx_fantasy_scores_match;
DROP INDEX IF EXISTS idx_fantasy_scores_athlete;
DROP INDEX IF EXISTS idx_fantasy_scores_team;
DROP TABLE IF EXISTS fantasy_scores;
DROP INDEX IF EXISTS idx_rosters_athlete;
DROP INDEX IF EXISTS idx_rosters_team;
DROP TABLE IF EXISTS fantasy_rosters;
DROP INDEX IF EXISTS idx_fantasy_teams_owner;
DROP INDEX IF EXISTS idx_fantasy_teams_league;
DROP TABLE IF EXISTS fantasy_teams;
DROP INDEX IF EXISTS idx_fantasy_leagues_sport;
DROP TABLE IF EXISTS fantasy_leagues;
-- +goose StatementEnd
