package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/api/internal/domain"
)

type TeamStore struct {
	db *pgxpool.Pool
}

func NewTeamStore(db *pgxpool.Pool) *TeamStore {
	return &TeamStore{db: db}
}

func (s *TeamStore) GetByID(ctx context.Context, id string) (*domain.Team, error) {
	var (
		t         domain.Team
		colorsRaw json.RawMessage
		crestURL  *string
	)
	err := s.db.QueryRow(ctx, sqlTeamByID, id).Scan(
		&t.ID, &t.Name, &t.Abbr, &colorsRaw, &crestURL,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(colorsRaw, &t.Colors)
	if crestURL != nil {
		t.CrestURL = *crestURL
	}
	return &t, nil
}

func (s *TeamStore) GetSportName(ctx context.Context, teamID string) (string, error) {
	var name string
	err := s.db.QueryRow(ctx, sqlTeamSportName, teamID).Scan(&name)
	if err != nil {
		return "Futebol", nil // safe fallback
	}
	return name, nil
}

func (s *TeamStore) ListHistory(ctx context.Context, teamID string) ([]domain.TeamSeasonGroup, error) {
	rows, err := s.db.Query(ctx, sqlTeamHistory, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grouped := make([]domain.TeamSeasonGroup, 0)
	idx := map[int]int{} // season → index in grouped

	for rows.Next() {
		var (
			sc       domain.SeasonCompetition
			season   int
			statsRaw json.RawMessage
		)
		if err := rows.Scan(
			&season,
			&sc.CompetitionID, &sc.CompetitionName, &sc.CompetitionSlug,
			&sc.Finish, &sc.FinalRank,
			&sc.IsLeague,
			&statsRaw,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(statsRaw, &sc.BasicStats)

		if _, ok := idx[season]; !ok {
			idx[season] = len(grouped)
			grouped = append(grouped, domain.TeamSeasonGroup{Season: season})
		}
		i := idx[season]
		grouped[i].Entries = append(grouped[i].Entries, sc)
	}
	return grouped, rows.Err()
}

// alias to avoid circular import conflicts with the domain package
type TeamSeasonGroup = domain.TeamSeasonGroup
