// Package events aggregates player statistics from match_events into
// athlete_season_stats. It is called both by the historical importer
// (after a bulk event fetch) and by the live RabbitMQ consumer.
package events

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Worker accumulates player stats from match_events.
type Worker struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Worker {
	return &Worker{db: db}
}

// ProcessEvent increments the appropriate counter in athlete_season_stats
// for a single incoming event. Designed for real-time use (live matches).
// For bulk historical recomputation use RebuildFromDB instead.
func (w *Worker) ProcessEvent(ctx context.Context, athleteID, competitionID string, season int, eventType string) error {
	col := statColumn(eventType)
	if col == "" {
		return nil // substitutions, var, etc. — not counted in stats
	}
	_, err := w.db.Exec(ctx, fmt.Sprintf(`
		INSERT INTO athlete_season_stats
			(athlete_id, competition_id, season, %s, updated_at)
		VALUES ($1, $2, $3, 1, now())
		ON CONFLICT (athlete_id, competition_id, season) DO UPDATE
			SET %s         = athlete_season_stats.%s + 1,
			    updated_at = now()
	`, col, col, col), athleteID, competitionID, season)
	return err
}

// RebuildFromDB recomputes ALL athlete_season_stats from the current
// match_events table. Safe to run multiple times (full replace via upsert).
// Typically called after a bulk historical event import completes.
func (w *Worker) RebuildFromDB(ctx context.Context) error {
	tx, err := w.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Recompute goals / cards from events that have an athlete attached.
	// Assists are stored in payload and handled in a second pass.
	_, err = tx.Exec(ctx, `
		INSERT INTO athlete_season_stats
			(athlete_id, competition_id, season,
			 goals, own_goals, penalty_goals,
			 yellow_cards, red_cards,
			 updated_at)
		SELECT
			me.athlete_id,
			m.competition_id,
			c.season,
			COUNT(*) FILTER (WHERE me.type = 'goal')         AS goals,
			COUNT(*) FILTER (WHERE me.type = 'own_goal')     AS own_goals,
			COUNT(*) FILTER (WHERE me.type = 'penalty_goal') AS penalty_goals,
			COUNT(*) FILTER (WHERE me.type = 'yellow')       AS yellow_cards,
			COUNT(*) FILTER (WHERE me.type = 'red')          AS red_cards,
			now()
		FROM match_events me
		JOIN matches      m ON m.id = me.match_id
		JOIN competitions c ON c.id = m.competition_id
		WHERE me.athlete_id IS NOT NULL
		GROUP BY me.athlete_id, m.competition_id, c.season
		ON CONFLICT (athlete_id, competition_id, season) DO UPDATE SET
			goals         = EXCLUDED.goals,
			own_goals     = EXCLUDED.own_goals,
			penalty_goals = EXCLUDED.penalty_goals,
			yellow_cards  = EXCLUDED.yellow_cards,
			red_cards     = EXCLUDED.red_cards,
			updated_at    = now()
	`)
	if err != nil {
		return fmt.Errorf("rebuild stats: %w", err)
	}

	// Second pass: count assists from payload->>'assist_id'
	_, err = tx.Exec(ctx, `
		INSERT INTO athlete_season_stats
			(athlete_id, competition_id, season, assists, updated_at)
		SELECT
			(me.payload->>'assist_id')::uuid,
			m.competition_id,
			c.season,
			COUNT(*) AS assists,
			now()
		FROM match_events me
		JOIN matches      m ON m.id = me.match_id
		JOIN competitions c ON c.id = m.competition_id
		WHERE me.type IN ('goal', 'penalty_goal')
		  AND me.payload->>'assist_id' IS NOT NULL
		  AND (me.payload->>'assist_id') ~ '^[0-9a-f-]{36}$'
		GROUP BY (me.payload->>'assist_id')::uuid, m.competition_id, c.season
		ON CONFLICT (athlete_id, competition_id, season) DO UPDATE SET
			assists    = EXCLUDED.assists,
			updated_at = now()
	`)
	if err != nil {
		return fmt.Errorf("rebuild assists: %w", err)
	}

	return tx.Commit(ctx)
}

func statColumn(eventType string) string {
	switch eventType {
	case "goal":         return "goals"
	case "own_goal":     return "own_goals"
	case "penalty_goal": return "penalty_goals"
	case "yellow":       return "yellow_cards"
	case "red":          return "red_cards"
	}
	return ""
}
