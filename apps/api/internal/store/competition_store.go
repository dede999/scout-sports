package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/api/internal/domain"
)

type CompetitionStore struct {
	db *pgxpool.Pool
}

func NewCompetitionStore(db *pgxpool.Pool) *CompetitionStore {
	return &CompetitionStore{db: db}
}

// GetSeasonInfo resolves a competition slug + season to a CompetitionSeason,
// which includes the stage UUID (needed by the standings endpoint) and the list
// of all seasons that have data for this competition.
func (s *CompetitionStore) GetSeasonInfo(ctx context.Context, slug string, season int) (*domain.CompetitionSeason, error) {
	var cs domain.CompetitionSeason

	err := s.db.QueryRow(ctx, `
		SELECT c.id, c.name, c.slug, c.country_code, c.tier, cs.id,
		       COUNT(m.id) FILTER (
		           WHERE m.status = 'finished'
		             AND m.score ? 'home' AND m.score ? 'away'
		       )::int AS matches_with_score,
		       -- expected = teams*(teams-1) for a full home-and-away round-robin
		       -- count distinct teams from the stage to derive it
		       (SELECT (COUNT(DISTINCT t.id) * (COUNT(DISTINCT t.id) - 1))::int
		        FROM (
		            SELECT home_team_id AS id FROM matches WHERE stage_id = cs.id
		            UNION
		            SELECT away_team_id FROM matches WHERE stage_id = cs.id
		        ) t)::int AS matches_expected
		FROM competitions c
		JOIN competition_stages cs ON cs.competition_id = c.id AND cs.slug = 'main'
		LEFT JOIN matches m ON m.stage_id = cs.id
		WHERE c.slug = $1 AND c.season = $2
		GROUP BY c.id, c.name, c.slug, c.country_code, c.tier, cs.id
	`, slug, season).Scan(
		&cs.ID, &cs.Name, &cs.Slug, &cs.CountryCode, &cs.Tier, &cs.StageID,
		&cs.MatchesWithScore, &cs.MatchesExpected,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	cs.Season = season

	rows, err := s.db.Query(ctx, `
		SELECT c2.season
		FROM competitions c2
		WHERE c2.slug = $1
		ORDER BY c2.season DESC
	`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var y int
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		cs.Seasons = append(cs.Seasons, y)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &cs, nil
}

// ListTopScorers returns the top-N scorers for a competition + season,
// ordered by goals desc then assists desc.
func (s *CompetitionStore) ListTopScorers(ctx context.Context, slug string, season, limit int) ([]domain.TopScorer, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			a.id, a.name,
			t.id,    t.name,    t.colors,
			ass.goals, ass.assists, ass.own_goals, ass.penalty_goals
		FROM athlete_season_stats ass
		JOIN athletes      a ON a.id = ass.athlete_id
		JOIN competitions  c ON c.id = ass.competition_id AND c.slug = $1
		LEFT JOIN teams    t ON t.id = a.current_team_id
		WHERE ass.season = $2 AND ass.goals > 0
		ORDER BY ass.goals DESC, ass.assists DESC
		LIMIT $3
	`, slug, season, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.TopScorer, 0)
	for rows.Next() {
		var sc domain.TopScorer
		var colorsRaw json.RawMessage
		if err := rows.Scan(
			&sc.AthleteID, &sc.AthleteName,
			&sc.TeamID, &sc.TeamName, &colorsRaw,
			&sc.Goals, &sc.Assists, &sc.OwnGoals, &sc.PenaltyGoals,
		); err != nil {
			return nil, err
		}
		if len(colorsRaw) > 0 {
			var c domain.TeamColors
			if json.Unmarshal(colorsRaw, &c) == nil {
				sc.TeamColors = &c
			}
		}
		result = append(result, sc)
	}
	return result, rows.Err()
}

// ListTopCards returns the top-N most carded players for a competition + season,
// ordered by red cards desc then yellow cards desc.
func (s *CompetitionStore) ListTopCards(ctx context.Context, slug string, season, limit int) ([]domain.TopCard, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			a.id, a.name,
			t.id,    t.name,    t.colors,
			ass.yellow_cards, ass.red_cards
		FROM athlete_season_stats ass
		JOIN athletes      a ON a.id = ass.athlete_id
		JOIN competitions  c ON c.id = ass.competition_id AND c.slug = $1
		LEFT JOIN teams    t ON t.id = a.current_team_id
		WHERE ass.season = $2 AND (ass.yellow_cards > 0 OR ass.red_cards > 0)
		ORDER BY ass.red_cards DESC, ass.yellow_cards DESC
		LIMIT $3
	`, slug, season, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.TopCard, 0)
	for rows.Next() {
		var tc domain.TopCard
		var colorsRaw json.RawMessage
		if err := rows.Scan(
			&tc.AthleteID, &tc.AthleteName,
			&tc.TeamID, &tc.TeamName, &colorsRaw,
			&tc.YellowCards, &tc.RedCards,
		); err != nil {
			return nil, err
		}
		if len(colorsRaw) > 0 {
			var c domain.TeamColors
			if json.Unmarshal(colorsRaw, &c) == nil {
				tc.TeamColors = &c
			}
		}
		result = append(result, tc)
	}
	return result, rows.Err()
}
