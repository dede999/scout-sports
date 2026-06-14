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
	DateFrom      *time.Time // lower bound only (no upper bound)
	CompetitionID string
	Limit         int
	OrderDesc     bool
}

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
		&scoreRaw, &clockRaw, &statsRaw, &externalID, &seriesID, &m.Round,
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

// List fetches matches filtered by the given criteria.
// The WHERE clause is built dynamically; only clause structure is interpolated —
// all values flow through parameterised placeholders ($N).
func (s *MatchStore) List(ctx context.Context, f MatchFilter) ([]domain.Match, error) {
	where := "WHERE 1=1"
	args := []any{}
	n := 1

	if f.Status != "" {
		where += fmt.Sprintf(" AND m.status = $%d", n)
		args = append(args, f.Status)
		n++
	}
	if f.DateStart != nil {
		where += fmt.Sprintf(" AND m.scheduled_at >= $%d AND m.scheduled_at < $%d", n, n+1)
		args = append(args, f.DateStart, f.DateEnd)
		n += 2
	} else if f.DateFrom != nil {
		where += fmt.Sprintf(" AND m.scheduled_at >= $%d", n)
		args = append(args, f.DateFrom)
		n++
	}
	if f.CompetitionID != "" {
		where += fmt.Sprintf(" AND m.competition_id = $%d", n)
		args = append(args, f.CompetitionID)
	}

	limit := 50
	if f.Limit > 0 && f.Limit <= 200 {
		limit = f.Limit
	}
	order := "ASC"
	if f.OrderDesc {
		order = "DESC"
	}

	q := fmt.Sprintf("SELECT %s %s %s ORDER BY m.scheduled_at %s LIMIT %d",
		matchCols, matchJoins, where, order, limit)

	rows, err := s.db.Query(ctx, q, args...)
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
	q := fmt.Sprintf("SELECT %s %s WHERE m.id = $1", matchCols, matchJoins)
	m, err := scanMatch(s.db.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, sqlMatchEvents, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			ev              domain.MatchEvent
			clockRaw, plRaw json.RawMessage
		)
		if err := rows.Scan(
			&ev.ID, &ev.MatchID, &ev.AthleteID, &ev.TeamID, &ev.Type,
			&clockRaw, &plRaw, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(clockRaw, &ev.ClockSnapshot)
		_ = json.Unmarshal(plRaw, &ev.Payload)
		m.Events = append(m.Events, ev)
	}
	return m, rows.Err()
}
