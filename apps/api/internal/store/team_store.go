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
	err := s.db.QueryRow(ctx, `
		SELECT id, name, abbr, colors, crest_url
		FROM teams WHERE id = $1
	`, id).Scan(&t.ID, &t.Name, &t.Abbr, &colorsRaw, &crestURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	_ = json.Unmarshal(colorsRaw, &t.Colors)
	if crestURL != nil {
		t.CrestURL = *crestURL
	}
	return &t, nil
}

func (s *TeamStore) ListHistory(ctx context.Context, teamID string) ([]domain.TeamSeasonGroup, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			tss.season,
			c.id, c.name, c.slug,
			tss.finish,
			tss.final_rank,
			tss.basic_stats
		FROM team_season_stats tss
		JOIN competitions c ON c.id = tss.competition_id
		WHERE tss.team_id = $1
		ORDER BY tss.season DESC, c.tier ASC, c.name ASC
	`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grouped := make([]TeamSeasonGroup, 0)
	idx := map[int]int{} // season → index in grouped

	for rows.Next() {
		var (
			sc         domain.SeasonCompetition
			season     int
			statsRaw   json.RawMessage
		)
		if err := rows.Scan(
			&season,
			&sc.CompetitionID, &sc.CompetitionName, &sc.CompetitionSlug,
			&sc.Finish, &sc.FinalRank,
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

// alias to avoid circular import conflicts
type TeamSeasonGroup = domain.TeamSeasonGroup
