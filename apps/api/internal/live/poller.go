package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type matchSnap struct {
	status string
	score  string
	clock  string
}

// Poll queries the DB every interval for live/halftime matches and broadcasts
// state changes to the Hub. Runs until ctx is cancelled.
func Poll(ctx context.Context, db *pgxpool.Pool, hub *Hub, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	snaps := make(map[string]matchSnap)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			poll(ctx, db, hub, snaps)
		}
	}
}

func poll(ctx context.Context, db *pgxpool.Pool, hub *Hub, snaps map[string]matchSnap) {
	rows, err := db.Query(ctx, `
		SELECT id, status, score::text, clock::text
		FROM matches
		WHERE status IN ('live', 'halftime')
	`)
	if err != nil {
		slog.Error("live poller: query failed", "err", err)
		return
	}
	defer rows.Close()

	seen := make(map[string]struct{})
	for rows.Next() {
		var id, status, score, clock string
		if err := rows.Scan(&id, &status, &score, &clock); err != nil {
			continue
		}
		seen[id] = struct{}{}

		prev, known := snaps[id]
		if known && prev.status == status && prev.score == score && prev.clock == clock {
			continue
		}
		snaps[id] = matchSnap{status, score, clock}

		if hub.Subscribers(id) == 0 {
			continue
		}
		hub.Broadcast(id, Msg{
			Type:    "match_update",
			MatchID: id,
			Status:  status,
			Score:   json.RawMessage(score),
			Clock:   json.RawMessage(clock),
		})
		slog.Info("live: broadcast", "match_id", id, "status", status)
	}

	// Remove snapshots for matches that left the live state.
	for id := range snaps {
		if _, ok := seen[id]; !ok {
			delete(snaps, id)
		}
	}
}
