package apifootball

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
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

var (
	BrasileiraoSerieA = LeagueConfig{
		ID: 71, Name: "Brasileirão Série A", Slug: "brasileirao-serie-a",
		Tier: 1, CountryCode: ptr("BRA"),
	}
	// Copa do Brasil is the main domestic cup — same tier as Série A.
	CopaDoBrasil = LeagueConfig{
		ID: 73, Name: "Copa do Brasil", Slug: "copa-do-brasil",
		Tier: 1, CountryCode: ptr("BRA"),
	}
)

// SeasonSummary is returned by ImportSeason with stats about what happened.
type SeasonSummary struct {
	League     string
	Season     int
	Imported   int
	TeamsAdded int
	Requests   int64
}

// Importer orchestrates fetching from api-football and writing to the DB.
type Importer struct {
	client    *Client
	store     *Store
	skipStats bool
	stop      *atomic.Bool // set true externally to halt at next season boundary
}

func NewImporter(client *Client, store *Store, skipStats bool, stop *atomic.Bool) *Importer {
	return &Importer{client: client, store: store, skipStats: skipStats, stop: stop}
}

// Stopped reports whether a stop has been requested.
func (im *Importer) Stopped() bool {
	return im.stop != nil && im.stop.Load()
}

// ImportSeason fetches and persists all matches (and optionally stats) for one
// season of a league. All writes are upserts — safe to re-run.
func (im *Importer) ImportSeason(ctx context.Context, league LeagueConfig, season int) (SeasonSummary, error) {
	reqsBefore := im.client.RequestCount()
	log := slog.With("league", league.Slug, "season", season)
	log.Info("import season: start")

	stageID, err := im.store.EnsureLeagueSeason(ctx, league.Name, league.Slug, season, league.Tier, league.CountryCode)
	if err != nil {
		return SeasonSummary{}, fmt.Errorf("ensure season: %w", err)
	}

	fixtures, err := im.client.Fixtures(ctx, league.ID, season)
	if err != nil {
		return SeasonSummary{}, fmt.Errorf("fetch fixtures: %w", err)
	}
	total := len(fixtures)
	log.Info("fixtures fetched", "count", total)

	var imported, teamsAdded int

	for i, f := range fixtures {
		if err := ctx.Err(); err != nil {
			fmt.Fprintln(os.Stdout)
			return SeasonSummary{}, err
		}

		// Live progress line (overwrites itself on stdout)
		fmt.Fprintf(os.Stdout, "\r  [%d | %s] %d/%d fixtures │ %d req total",
			season, league.Name, i+1, total, im.client.RequestCount())

		homeID, newHome, err := im.resolveOrFetch(ctx, f.Teams.Home.ID, f.Teams.Home.Name)
		if err != nil {
			return SeasonSummary{}, err
		}
		awayID, newAway, err := im.resolveOrFetch(ctx, f.Teams.Away.ID, f.Teams.Away.Name)
		if err != nil {
			return SeasonSummary{}, err
		}
		if newHome {
			teamsAdded++
		}
		if newAway {
			teamsAdded++
		}

		if homeID == "" || awayID == "" {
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

		// Resolve competition_id from stage
		var compID string
		_ = im.store.db.QueryRow(ctx,
			`SELECT competition_id FROM competition_stages WHERE id = $1`, stageID,
		).Scan(&compID)

		m := MatchRow{
			ID:          fixtureUUID(f.Fixture.ID),
			SportID:     footballSportID,
			CompID:      compID,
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

		if err := im.store.UpsertMatch(ctx, m); err != nil {
			return SeasonSummary{}, fmt.Errorf("upsert fixture %d: %w", f.Fixture.ID, err)
		}
		imported++
	}

	// Commit the progress line
	fmt.Fprintln(os.Stdout)

	if err := im.store.AggregateSeasonStats(ctx, stageID, season); err != nil {
		return SeasonSummary{}, fmt.Errorf("aggregate season stats: %w", err)
	}

	summary := SeasonSummary{
		League:     league.Name,
		Season:     season,
		Imported:   imported,
		TeamsAdded: teamsAdded,
		Requests:   im.client.RequestCount() - reqsBefore,
	}
	log.Info("import season: complete",
		"imported", imported, "teams_added", teamsAdded, "requests", summary.Requests)
	return summary, nil
}

// resolveOrFetch resolves a team by external ID or name, auto-fetching from the
// API and inserting a new row when neither lookup succeeds.
// Returns ("", false, nil) only when the API also has no data for this team.
func (im *Importer) resolveOrFetch(ctx context.Context, apiID int, name string) (id string, isNew bool, err error) {
	id, err = im.store.ResolveTeam(ctx, apiID, name)
	if err != nil || id != "" {
		return id, false, err
	}

	// Not in DB — fetch from api-football and create
	teamData, err := im.client.Team(ctx, apiID)
	if err != nil {
		slog.Warn("team API fetch failed", "api_id", apiID, "name", name, "error", err)
		return "", false, nil
	}
	if teamData == nil {
		slog.Warn("team not found in api-football either", "api_id", apiID, "name", name)
		return "", false, nil
	}

	id, err = im.store.EnsureTeam(ctx, teamData.Team.ID, teamData.Team.Name,
		teamData.Team.Country, teamData.Team.Logo)
	if err != nil {
		return "", false, fmt.Errorf("ensure team %q: %w", name, err)
	}
	return id, true, nil
}

// ─── Standings import ──────────────────────────────────────────────────────────

// StandingsSummary reports what happened during ImportStandings.
type StandingsSummary struct {
	League  string
	Season  int
	Teams   int    // rows written to standings
	Skipped bool   // true when the guard blocked execution
	Reason  string // why it was skipped
}

// ImportStandings aggregates standings for one league season from stored
// match results and upserts into the standings table.
//
// Guard: the season is skipped unless:
//   - at least one finished match exists in the stage
//   - every finished match has events_fetched=true  (bypass with force=true)
//
// If zones haven't been seeded yet for this stage, default zones are created
// before the aggregation runs (only for known league types like Série A).
func (im *Importer) ImportStandings(ctx context.Context, league LeagueConfig, season int, force bool) (StandingsSummary, error) {
	summary := StandingsSummary{League: league.Name, Season: season}

	stageID, err := im.store.EnsureLeagueSeason(ctx, league.Name, league.Slug, season, league.Tier, league.CountryCode)
	if err != nil {
		return summary, fmt.Errorf("ensure season: %w", err)
	}

	// ── Guard ────────────────────────────────────────────────────────────────
	finished, missingEvents, err := im.store.StandingsCheck(ctx, stageID)
	if err != nil {
		return summary, fmt.Errorf("standings check: %w", err)
	}
	if finished == 0 {
		summary.Skipped = true
		summary.Reason = "no finished matches — run --mode=historical first"
		return summary, nil
	}
	if missingEvents > 0 && !force {
		summary.Skipped = true
		summary.Reason = fmt.Sprintf(
			"%d/%d finished matches missing events — run --mode=events first, or use --force",
			missingEvents, finished,
		)
		return summary, nil
	}

	// ── Seed zones (once) if this is a known league ───────────────────────
	zones := leagueZones(league.ID)
	if len(zones) > 0 {
		if err := im.store.EnsureZones(ctx, stageID, zones); err != nil {
			return summary, fmt.Errorf("ensure zones: %w", err)
		}
	}

	// ── Aggregate ─────────────────────────────────────────────────────────
	n, err := im.store.AggregateStandings(ctx, stageID)
	if err != nil {
		return summary, fmt.Errorf("aggregate standings: %w", err)
	}
	summary.Teams = n
	return summary, nil
}

// leagueZones returns the default standing zones for known api-football league IDs.
// Returns nil for leagues that don't use a simple league-table format.
func leagueZones(leagueID int) []ZoneDef {
	switch leagueID {
	case 71: // Brasileirão Série A
		return BrasileiraoSerieAZones
	}
	return nil
}

// ─── Event import ──────────────────────────────────────────────────────────────

// EventsSummary collects statistics from ImportMatchEvents.
type EventsSummary struct {
	League      string
	Season      int
	Processed   int   // matches whose events were fetched this run
	Skipped     int   // matches already marked events_fetched
	EventsSaved int   // total individual events stored
	Requests    int64 // API calls used
}

// ImportMatchEvents fetches and stores events for every finished match in a
// league season that has not yet been event-imported (events_fetched = false).
// Each match uses one API request. Safe to re-run — already-fetched matches
// are skipped via the events_fetched flag.
func (im *Importer) ImportMatchEvents(ctx context.Context, league LeagueConfig, season int) (EventsSummary, error) {
	reqsBefore := im.client.RequestCount()
	summary := EventsSummary{League: league.Name, Season: season}

	stageID, err := im.store.EnsureLeagueSeason(ctx, league.Name, league.Slug, season, league.Tier, league.CountryCode)
	if err != nil {
		return summary, fmt.Errorf("ensure season: %w", err)
	}

	var compID string
	if err := im.store.db.QueryRow(ctx,
		`SELECT competition_id FROM competition_stages WHERE id = $1`, stageID,
	).Scan(&compID); err != nil {
		return summary, fmt.Errorf("get competition_id: %w", err)
	}

	// Collect finished matches with their api-football fixture ID
	rows, err := im.store.db.Query(ctx, `
		SELECT id, external_id, home_team_id, away_team_id, events_fetched
		FROM matches
		WHERE stage_id = $1 AND status = 'finished' AND external_id LIKE 'apifootball:%'
		ORDER BY scheduled_at ASC
	`, stageID)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	type entry struct {
		id        string
		fixtureID int
		homeTeam  string
		awayTeam  string
		fetched   bool
	}

	var matches []entry
	for rows.Next() {
		var e entry
		var extID string
		if err := rows.Scan(&e.id, &extID, &e.homeTeam, &e.awayTeam, &e.fetched); err != nil {
			return summary, err
		}
		parts := strings.SplitN(extID, ":", 2)
		if len(parts) != 2 {
			continue
		}
		fid, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}
		e.fixtureID = fid
		matches = append(matches, e)
	}
	if err := rows.Err(); err != nil {
		return summary, err
	}

	total := len(matches)

	for i, m := range matches {
		if err := ctx.Err(); err != nil {
			fmt.Fprintln(os.Stdout)
			return summary, err
		}
		if im.stop != nil && im.stop.Load() {
			break
		}

		fmt.Fprintf(os.Stdout, "\r  [%d | %s] events %d/%d │ %d req total",
			season, league.Name, i+1, total, im.client.RequestCount())

		if m.fetched {
			summary.Skipped++
			continue
		}

		// Build api-football team ID → internal team UUID map for this match
		teamMap := map[int]string{}
		for _, pair := range []struct{ internal string }{
			{m.homeTeam}, {m.awayTeam},
		} {
			extStr, err := im.store.GetTeamExternalID(ctx, pair.internal)
			if err != nil || extStr == "" {
				continue
			}
			apiID, err := strconv.Atoi(extStr)
			if err != nil {
				continue
			}
			teamMap[apiID] = pair.internal
		}

		apiEvents, err := im.client.Events(ctx, m.fixtureID)
		if err != nil {
			slog.Warn("events fetch failed — skipping", "fixture_id", m.fixtureID, "error", err)
			continue
		}

		var rows []EventRow
		for _, ev := range apiEvents {
			evType := mapEventType(ev.Type, ev.Detail)
			if evType == "" {
				continue // VAR, unknown
			}

			// Resolve team
			teamID, ok := teamMap[ev.Team.ID]
			if !ok {
				resolved, err := im.store.ResolveTeam(ctx, ev.Team.ID, ev.Team.Name)
				if err != nil || resolved == "" {
					slog.Warn("event team unresolvable", "api_team_id", ev.Team.ID)
					continue
				}
				teamMap[ev.Team.ID] = resolved
				teamID = resolved
			}

			// Resolve or create the main player (scorer / card recipient / player off)
			var athleteID *string
			if ev.Player.ID != nil && *ev.Player.ID > 0 && ev.Player.Name != "" {
				aid, err := im.store.EnsureAthlete(ctx, *ev.Player.ID, ev.Player.Name, teamID)
				if err != nil {
					slog.Warn("ensure athlete failed", "name", ev.Player.Name, "error", err)
				} else {
					athleteID = &aid
				}
			}

			// Build payload
			payload := map[string]any{"detail": ev.Detail}
			if ev.Player.Name != "" {
				payload["player_name"] = ev.Player.Name
			}

			// Resolve assist player (for goals)
			if ev.Assist.ID != nil && *ev.Assist.ID > 0 && ev.Assist.Name != "" {
				assistTeamID := teamID // assist is typically same team as scorer
				assistID, err := im.store.EnsureAthlete(ctx, *ev.Assist.ID, ev.Assist.Name, assistTeamID)
				if err == nil {
					payload["assist_name"] = ev.Assist.Name
					payload["assist_id"]   = assistID
				}
			}

			rows = append(rows, EventRow{
				MatchID:   m.id,
				AthleteID: athleteID,
				TeamID:    teamID,
				Type:      evType,
				Elapsed:   ev.Time.Elapsed,
				Extra:     ev.Time.Extra,
				Payload:   payload,
			})
		}

		if err := im.store.SaveMatchEvents(ctx, rows); err != nil {
			slog.Warn("save events failed — skipping", "match_id", m.id, "error", err)
			continue
		}
		if err := im.store.MarkEventsFetched(ctx, m.id); err != nil {
			slog.Warn("mark events_fetched failed", "match_id", m.id, "error", err)
		}
		summary.EventsSaved += len(rows)
		summary.Processed++
	}

	fmt.Fprintln(os.Stdout)
	summary.Requests = im.client.RequestCount() - reqsBefore
	return summary, nil
}

// mapEventType maps api-football event type/detail strings to our MatchEventType.
// Returns "" for events we intentionally ignore (VAR, unknown).
func mapEventType(evType, detail string) string {
	switch strings.ToLower(evType) {
	case "goal":
		switch strings.ToLower(detail) {
		case "own goal":
			return "own_goal"
		case "penalty":
			return "penalty_goal"
		default:
			return "goal"
		}
	case "card":
		switch strings.ToLower(detail) {
		case "yellow card":
			return "yellow"
		case "red card", "second yellow card":
			return "red"
		}
	case "subst":
		return "sub"
	}
	return ""
}

// ─── Helpers ───────────────────────────────────────────────────────────────────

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

// ─── Quota helpers ─────────────────────────────────────────────────────────────

func EstimateRequests(fixtureCount int, withStats bool) int {
	base := 1
	if withStats {
		return base + fixtureCount
	}
	return base
}

func QuotaForSeason(season int, fixtureCount int, withStats bool) string {
	reqs := EstimateRequests(fixtureCount, withStats)
	mode := "results only"
	if withStats {
		mode = "results + stats"
	}
	return fmt.Sprintf("season %d: ~%d req (%s) — %s",
		season, reqs, mode, estimateDays(reqs))
}

func estimateDays(reqs int) string {
	freeDays := (reqs + 99) / 100
	if freeDays <= 1 {
		return "fits in free tier (100 req/day)"
	}
	return fmt.Sprintf("needs %s days on free tier, 1 day on paid ($15/mo)", strconv.Itoa(freeDays))
}
