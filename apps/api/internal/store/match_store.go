package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/api/internal/domain"
)

type MatchStore struct {
	db *pgxpool.Pool
}

func NewMatchStore(db *pgxpool.Pool) *MatchStore {
	return &MatchStore{db: db}
}

type MatchFilter struct {
	Status        string
	DateStart     *time.Time
	DateEnd       *time.Time
	CompetitionID string
	Limit         int
	OrderDesc     bool
}

const matchSelectCols = `
	m.id, m.sport_id, m.competition_id, m.stage_id,
	m.home_team_id, m.away_team_id, m.scheduled_at, m.status,
	m.score, m.clock, m.stats, m.external_id, m.series_id,
	ht.id, ht.name, ht.abbr, ht.colors, ht.crest_url,
	at.id, at.name, at.abbr, at.colors, at.crest_url,
	c.id, c.name, c.slug, c.country_code, c.tier`

const matchJoins = `
	FROM matches m
	JOIN teams ht ON ht.id = m.home_team_id
	JOIN teams at ON at.id = m.away_team_id
	LEFT JOIN competitions c ON c.id = m.competition_id`

func scanMatch(row pgx.Row) (*domain.Match, error) {
	var (
		m                            domain.Match
		ht, at                       domain.Team
		scoreRaw, clockRaw, statsRaw json.RawMessage
		htColorsRaw, atColorsRaw     json.RawMessage
		externalID, seriesID         *string
		htCrestURL, atCrestURL       *string
		compID, compName, compSlug   *string
		compCountry                  *string
		compTier                     *int
	)
	err := row.Scan(
		&m.ID, &m.SportID, &m.CompetitionID, &m.StageID,
		&m.HomeTeamID, &m.AwayTeamID, &m.ScheduledAt, &m.Status,
		&scoreRaw, &clockRaw, &statsRaw, &externalID, &seriesID,
		&ht.ID, &ht.Name, &ht.Abbr, &htColorsRaw, &htCrestURL,
		&at.ID, &at.Name, &at.Abbr, &atColorsRaw, &atCrestURL,
		&compID, &compName, &compSlug, &compCountry, &compTier,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(scoreRaw, &m.Score)
	_ = json.Unmarshal(clockRaw, &m.Clock)
	_ = json.Unmarshal(statsRaw, &m.Stats)
	_ = json.Unmarshal(htColorsRaw, &ht.Colors)
	_ = json.Unmarshal(atColorsRaw, &at.Colors)
	if externalID != nil {
		m.ExternalID = *externalID
	}
	m.SeriesID = seriesID
	if htCrestURL != nil {
		ht.CrestURL = *htCrestURL
	}
	if atCrestURL != nil {
		at.CrestURL = *atCrestURL
	}
	m.HomeTeam = &ht
	m.AwayTeam = &at
	if compID != nil {
		comp := domain.CompetitionMeta{
			ID:          *compID,
			Name:        *compName,
			Slug:        *compSlug,
			CountryCode: compCountry,
		}
		if compTier != nil {
			comp.Tier = *compTier
		}
		m.Competition = &comp
	}
	return &m, nil
}

func (s *MatchStore) List(ctx context.Context, f MatchFilter) ([]domain.Match, error) {
	where := "WHERE 1=1"
	args := []any{}
	i := 1

	if f.Status != "" {
		where += fmt.Sprintf(" AND m.status = $%d", i)
		args = append(args, f.Status)
		i++
	}
	if f.DateStart != nil {
		where += fmt.Sprintf(" AND m.scheduled_at >= $%d AND m.scheduled_at < $%d", i, i+1)
		args = append(args, f.DateStart, f.DateEnd)
		i += 2
	}
	if f.CompetitionID != "" {
		where += fmt.Sprintf(" AND m.competition_id = $%d", i)
		args = append(args, f.CompetitionID)
		i++
	}

	limit := 50
	if f.Limit > 0 && f.Limit <= 200 {
		limit = f.Limit
	}

	order := "ASC"
	if f.OrderDesc {
		order = "DESC"
	}
	query := fmt.Sprintf("SELECT %s %s %s ORDER BY m.scheduled_at %s LIMIT %d",
		matchSelectCols, matchJoins, where, order, limit)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]domain.Match, 0)
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, *m)
	}
	return matches, rows.Err()
}

func (s *MatchStore) GetByID(ctx context.Context, id string) (*domain.Match, error) {
	query := fmt.Sprintf("SELECT %s %s WHERE m.id = $1", matchSelectCols, matchJoins)
	m, err := scanMatch(s.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, match_id, athlete_id, team_id, type,
		       clock_snapshot, payload, created_at
		FROM match_events
		WHERE match_id = $1
		ORDER BY created_at ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			ev                        domain.MatchEvent
			clockRaw, payloadRaw      json.RawMessage
		)
		if err := rows.Scan(
			&ev.ID, &ev.MatchID, &ev.AthleteID, &ev.TeamID, &ev.Type,
			&clockRaw, &payloadRaw, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(clockRaw, &ev.ClockSnapshot)
		_ = json.Unmarshal(payloadRaw, &ev.Payload)
		m.Events = append(m.Events, ev)
	}
	return m, rows.Err()
}
