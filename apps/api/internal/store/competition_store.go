package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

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

func (s *CompetitionStore) GetSeasonInfo(ctx context.Context, slug string, season int) (*domain.CompetitionSeason, error) {
	var cs domain.CompetitionSeason

	err := s.db.QueryRow(ctx, sqlCompetitionSeasonInfo, slug, season).Scan(
		&cs.ID, &cs.Name, &cs.Slug, &cs.CountryCode, &cs.Tier, &cs.StageID,
		&cs.MatchesWithScore, &cs.MatchesWithEvents, &cs.MatchesExpected,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	cs.Season = season

	rows, err := s.db.Query(ctx, sqlCompetitionSeasons, slug)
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
	return &cs, rows.Err()
}

func (s *CompetitionStore) ListAll(ctx context.Context) ([]domain.CompetitionMeta, error) {
	rows, err := s.db.Query(ctx, sqlCompetitionListAll)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.CompetitionMeta
	for rows.Next() {
		var m domain.CompetitionMeta
		if err := rows.Scan(&m.ID, &m.Name, &m.Slug, &m.CountryCode, &m.Tier, &m.LatestSeason); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *CompetitionStore) GetRounds(ctx context.Context, slug string, season int) ([]domain.KnockoutRound, error) {
	rows, err := s.db.Query(ctx, sqlCompetitionRounds, slug, season)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allMatches []domain.Match
	for rows.Next() {
		var m domain.Match
		var ht, at domain.Team
		var scoreRaw, htColors, atColors json.RawMessage
		if err := rows.Scan(
			&m.ID, &m.HomeTeamID, &m.AwayTeamID, &m.ScheduledAt, &m.Status,
			&scoreRaw, &m.Round,
			&ht.ID, &ht.Name, &ht.Abbr, &htColors, &ht.CrestURL,
			&at.ID, &at.Name, &at.Abbr, &atColors, &at.CrestURL,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(scoreRaw, &m.Score)
		_ = json.Unmarshal(htColors, &ht.Colors)
		_ = json.Unmarshal(atColors, &at.Colors)
		m.HomeTeam = &ht
		m.AwayTeam = &at
		allMatches = append(allMatches, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Group by round label, preserving insertion order for the chronological sort below.
	roundOrder := []string{}
	roundMap := map[string][]domain.Match{}
	for _, m := range allMatches {
		label := ""
		if m.Round != nil {
			label = *m.Round
		}
		if _, seen := roundMap[label]; !seen {
			roundOrder = append(roundOrder, label)
		}
		roundMap[label] = append(roundMap[label], m)
	}

	// Sort rounds by the earliest scheduled match within each round.
	sort.Slice(roundOrder, func(i, j int) bool {
		ti := roundMap[roundOrder[i]][0].ScheduledAt
		for _, m := range roundMap[roundOrder[i]] {
			if m.ScheduledAt.Before(ti) {
				ti = m.ScheduledAt
			}
		}
		tj := roundMap[roundOrder[j]][0].ScheduledAt
		for _, m := range roundMap[roundOrder[j]] {
			if m.ScheduledAt.Before(tj) {
				tj = m.ScheduledAt
			}
		}
		return ti.Before(tj)
	})

	// Pair matches into series: two legs between the same pair = 2-leg knockout.
	var result []domain.KnockoutRound
	for i, label := range roundOrder {
		type pairKey struct{ a, b string }
		seriesMap := map[pairKey]*domain.KnockoutSeries{}
		var seriesOrder []pairKey

		for _, m := range roundMap[label] {
			a, b := m.HomeTeamID, m.AwayTeamID
			if a > b {
				a, b = b, a
			}
			k := pairKey{a, b}
			if _, ok := seriesMap[k]; !ok {
				seriesMap[k] = &domain.KnockoutSeries{
					HomeTeam:   m.HomeTeam,
					AwayTeam:   m.AwayTeam,
					HomeTeamID: m.HomeTeamID,
					AwayTeamID: m.AwayTeamID,
				}
				seriesOrder = append(seriesOrder, k)
			}
			seriesMap[k].Legs = append(seriesMap[k].Legs, m)
		}

		round := domain.KnockoutRound{Label: label, Order: i}
		for _, k := range seriesOrder {
			round.Series = append(round.Series, *seriesMap[k])
		}
		result = append(result, round)
	}

	return result, nil
}

func (s *CompetitionStore) ListTopScorers(ctx context.Context, slug string, season, limit int) ([]domain.TopScorer, error) {
	rows, err := s.db.Query(ctx, sqlTopScorers, slug, season, limit)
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

func (s *CompetitionStore) ListTopCards(ctx context.Context, slug string, season, limit int) ([]domain.TopCard, error) {
	rows, err := s.db.Query(ctx, sqlTopCards, slug, season, limit)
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
