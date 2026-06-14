package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/api/internal/domain"
)

type StandingsStore struct {
	db *pgxpool.Pool
}

func NewStandingsStore(db *pgxpool.Pool) *StandingsStore {
	return &StandingsStore{db: db}
}

func (s *StandingsStore) ListByStage(ctx context.Context, stageID string) ([]domain.Standing, error) {
	rows, err := s.db.Query(ctx, sqlStandingsByStage, stageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Standing, 0)
	for rows.Next() {
		var (
			st        domain.Standing
			t         domain.Team
			extraRaw  json.RawMessage
			colorsRaw json.RawMessage
			crestURL  *string
		)
		if err := rows.Scan(
			&st.ID, &st.StageID, &st.TeamID,
			&st.RankOverall, &st.RankInGroup, &st.GroupName, &st.Seed,
			&st.Played, &st.Wins, &st.Draws, &st.Losses,
			&st.GoalsFor, &st.GoalsAgainst, &st.GoalDiff, &st.Points,
			&st.Form, &st.Clinched, &st.ZoneID, &st.WCRank,
			&st.BracketPartition, &extraRaw,
			&t.ID, &t.Name, &t.Abbr, &colorsRaw, &crestURL,
			&st.ZoneColor, &st.ZoneName,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(extraRaw, &st.ExtraStats)
		_ = json.Unmarshal(colorsRaw, &t.Colors)
		if crestURL != nil {
			t.CrestURL = *crestURL
		}
		st.Team = &t
		result = append(result, st)
	}
	return result, rows.Err()
}
