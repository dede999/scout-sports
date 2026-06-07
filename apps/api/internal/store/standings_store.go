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
	rows, err := s.db.Query(ctx, `
		SELECT
			st.id, st.stage_id, st.team_id,
			st.rank_overall, st.rank_in_group, st.group_name, st.seed,
			st.played, st.wins, st.draws, st.losses,
			st.goals_for, st.goals_against, st.goal_diff, st.points,
			st.form, st.clinched, st.zone_id, st.wc_rank,
			st.bracket_partition, st.extra_stats,
			t.id, t.name, t.abbr, t.colors, t.crest_url,
			sz.color AS zone_color,
			sz.name  AS zone_name
		FROM standings st
		JOIN teams t ON t.id = st.team_id
		LEFT JOIN standing_zones sz ON sz.id = st.zone_id
		WHERE st.stage_id = $1
		ORDER BY st.rank_overall ASC NULLS LAST, st.points DESC, st.goal_diff DESC
	`, stageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Standing, 0)
	for rows.Next() {
		var (
			st          domain.Standing
			t           domain.Team
			extraRaw    json.RawMessage
			colorsRaw   json.RawMessage
			crestURL    *string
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
