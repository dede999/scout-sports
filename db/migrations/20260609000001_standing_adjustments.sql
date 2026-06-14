-- +goose Up
-- Stores manual point adjustments (deductions or bonuses) applied on top of
-- calculated standings. Negative points_delta = deduction. The reason field
-- is shown to users as an observation on the standings table.
CREATE TABLE standing_adjustments (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    stage_id     UUID        NOT NULL REFERENCES competition_stages(id) ON DELETE CASCADE,
    team_id      UUID        NOT NULL REFERENCES teams(id),
    points_delta INTEGER     NOT NULL,
    reason       TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (stage_id, team_id, reason)
);

-- 2013 Brasileirão: CBF deducted 5 points from Portuguesa and Flamengo
-- for fielding ineligible players.
INSERT INTO standing_adjustments (stage_id, team_id, points_delta, reason)
SELECT cs.id, t.id, -4, 'Escalação irregular (punição CBF)'
FROM (VALUES ('Portuguesa'), ('Flamengo')) AS v(t_name)
JOIN teams t ON t.name = v.t_name
JOIN competition_stages cs ON cs.slug = 'main'
JOIN competitions c ON c.id = cs.competition_id
    AND c.name = 'Brasileirão Série A'
    AND c.season = 2013;

-- +goose Down
DROP TABLE IF EXISTS standing_adjustments;
