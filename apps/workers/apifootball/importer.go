package apifootball

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// LeagueConfig describes a league to import.
type LeagueConfig struct {
	ID          int
	Name        string
	Slug        string
	Tier        int
	CountryCode *string // nil for international competitions
}

// BrasileiraoSerieA is the api-football league ID for the Brasileirão Série A.
var BrasileiraoSerieA = LeagueConfig{
	ID:          71,
	Name:        "Brasileirão Série A",
	Slug:        "brasileirao-serie-a",
	Tier:        1,
	CountryCode: ptr("BRA"),
}

// Importer orchestrates fetching from api-football and writing to the DB.
type Importer struct {
	client    *Client
	store     *Store
	skipStats bool // set true to avoid the per-match stats API call (saves quota)
}

func NewImporter(client *Client, store *Store, skipStats bool) *Importer {
	return &Importer{client: client, store: store, skipStats: skipStats}
}

// ImportSeason fetches and persists all matches (and optionally stats) for one
// season of a league. Safe to re-run — all writes are upserts.
func (im *Importer) ImportSeason(ctx context.Context, league LeagueConfig, season int) error {
	log := slog.With("league", league.Slug, "season", season)
	log.Info("import season: start")

	stageID, err := im.store.EnsureLeagueSeason(ctx, league.Name, league.Slug, season, league.Tier, league.CountryCode)
	if err != nil {
		return fmt.Errorf("ensure season: %w", err)
	}

	fixtures, err := im.client.Fixtures(ctx, league.ID, season)
	if err != nil {
		return fmt.Errorf("fetch fixtures: %w", err)
	}
	log.Info("import season: fixtures fetched", "count", len(fixtures))

	var (
		imported  int
		skipped   int
		noTeam    int
	)

	for _, f := range fixtures {
		if err := ctx.Err(); err != nil {
			return err
		}

		homeID, err := im.store.ResolveTeam(ctx, f.Teams.Home.ID, f.Teams.Home.Name)
		if err != nil {
			return fmt.Errorf("resolve home team %q: %w", f.Teams.Home.Name, err)
		}
		awayID, err := im.store.ResolveTeam(ctx, f.Teams.Away.ID, f.Teams.Away.Name)
		if err != nil {
			return fmt.Errorf("resolve away team %q: %w", f.Teams.Away.Name, err)
		}

		if homeID == "" || awayID == "" {
			slog.Warn("team not found, skipping fixture",
				"fixture_id", f.Fixture.ID,
				"home", f.Teams.Home.Name,
				"away", f.Teams.Away.Name,
			)
			noTeam++
			continue
		}

		scheduledAt, err := time.Parse(time.RFC3339, f.Fixture.Date)
		if err != nil {
			scheduledAt, _ = time.Parse("2006-01-02T15:04:05-07:00", f.Fixture.Date)
		}

		status := mapStatus(f.Fixture.Status.Short)
		score := map[string]any{}
		if s := f.Score.FullTime; s.Home != nil && s.Away != nil {
			score["home"] = *s.Home
			score["away"] = *s.Away
		}
		clock := map[string]any{}
		if f.Fixture.Status.Elapsed != nil {
			clock["elapsed"] = *f.Fixture.Status.Elapsed
		}

		var stats map[string]any
		if !im.skipStats && status == "finished" {
			statsItems, err := im.client.Statistics(ctx, f.Fixture.ID)
			if err != nil {
				slog.Warn("stats fetch failed, continuing without stats",
					"fixture_id", f.Fixture.ID, "error", err)
			} else {
				stats = MapStats(statsItems)
			}
		}
		if stats == nil {
			stats = map[string]any{}
		}

		m := MatchRow{
			ID:          fixtureUUID(f.Fixture.ID),
			SportID:     footballSportID,
			CompID:      "", // filled by stage
			StageID:     stageID,
			HomeTeamID:  homeID,
			AwayTeamID:  awayID,
			ScheduledAt: scheduledAt,
			Status:      status,
			Score:       score,
			Clock:       clock,
			Stats:       stats,
			ExternalID:  fmt.Sprintf("apifootball:%d", f.Fixture.ID),
		}

		// Resolve competition_id from stage
		if m.CompID == "" {
			_ = im.store.db.QueryRow(ctx,
				`SELECT competition_id FROM competition_stages WHERE id = $1`, stageID,
			).Scan(&m.CompID)
		}

		if err := im.store.UpsertMatch(ctx, m); err != nil {
			return fmt.Errorf("upsert match fixture %d: %w", f.Fixture.ID, err)
		}
		imported++

		if imported%50 == 0 {
			log.Info("import season: progress", "imported", imported, "skipped", skipped)
		}
	}

	log.Info("import season: matches done",
		"imported", imported, "skipped", skipped, "no_team", noTeam)

	// Aggregate season stats from all finished matches
	if err := im.store.AggregateSeasonStats(ctx, stageID, season); err != nil {
		return fmt.Errorf("aggregate season stats: %w", err)
	}
	log.Info("import season: complete")
	return nil
}

// ImportRange imports a contiguous range of seasons [from, to] inclusive.
func (im *Importer) ImportRange(ctx context.Context, league LeagueConfig, from, to int) error {
	for season := from; season <= to; season++ {
		if err := im.ImportSeason(ctx, league, season); err != nil {
			return fmt.Errorf("season %d: %w", season, err)
		}
	}
	return nil
}

// ─── Helpers ───────────────────────────────────────────────────────────────────

// mapStatus converts api-football fixture status codes to our domain statuses.
func mapStatus(short string) string {
	switch strings.ToUpper(short) {
	case "NS", "TBD":
		return "scheduled"
	case "1H", "2H", "ET", "P", "LIVE":
		return "live"
	case "HT":
		return "halftime"
	case "FT", "AET", "PEN":
		return "finished"
	case "PST", "SUSP", "INT":
		return "postponed"
	case "CANC", "ABD", "AWD", "WO":
		return "cancelled"
	}
	return "scheduled"
}

func ptr[T any](v T) *T { return &v }

// ─── Quota tracking helper ─────────────────────────────────────────────────────

// EstimateRequests returns how many API calls a season import will consume.
// Use this before importing to check if you have enough quota.
func EstimateRequests(fixtureCount int, withStats bool) int {
	base := 1 // one fixtures call
	if withStats {
		return base + fixtureCount
	}
	return base
}

// QuotaForSeason is a convenience helper to print a human-readable quota estimate.
func QuotaForSeason(season int, fixtureCount int, withStats bool) string {
	reqs := EstimateRequests(fixtureCount, withStats)
	mode := "results only"
	if withStats {
		mode = "results + stats"
	}
	return fmt.Sprintf("season %d: ~%d requests (%s) — %s",
		season, reqs, mode,
		estimateDays(reqs),
	)
}

func estimateDays(reqs int) string {
	freeDays := (reqs + 99) / 100
	if freeDays <= 1 {
		return "fits in free tier (100 req/day)"
	}
	return fmt.Sprintf("needs %s days on free tier, 1 day on paid ($15/mo)", strconv.Itoa(freeDays))
}
