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

	"golang.org/x/sync/errgroup"
)

// LeagueConfig describes a league to import.
type LeagueConfig struct {
	ID                int
	Name              string
	Slug              string
	Tier              int
	CountryCode       *string         // nil for international competitions
	HasGroups         bool            // true for tournaments with group stage standings from API
	Transitions       []TransitionDef // qualification/relegation paths; empty for cups
	SkipRoundPrefixes []string        // round name prefixes excluded from bracket view (qualifying rounds)
}

var (
	// ── Brasil ────────────────────────────────────────────────────────────────
	BrasileiraoSerieA = LeagueConfig{
		ID: 71, Name: "Brasileirão Série A", Slug: "brasileirao-serie-a",
		Tier: 1, CountryCode: ptr("BRA"),
		Transitions: []TransitionDef{
			{1, 6,   "Libertadores (Grupos)", "#00C896", "direct"},
			{7, 12,  "Sul-Americana",         "#FACC15", "direct"},
			{17, 20, "Rebaixamento",          "#FF4D4D", "direct"},
		},
	}
	CopaDoBrasil = LeagueConfig{
		ID: 73, Name: "Copa do Brasil", Slug: "copa-do-brasil",
		Tier: 1, CountryCode: ptr("BRA"),
		// knockout cup — no league-table transitions
	}

	// ── Inglaterra ────────────────────────────────────────────────────────────
	PremierLeague = LeagueConfig{
		ID: 39, Name: "Premier League", Slug: "premier-league",
		Tier: 1, CountryCode: ptr("GBR"),
		Transitions: []TransitionDef{
			{1, 4,   "UEFA Champions League",  "#00C896", "direct"},
			{5, 5,   "UEFA Europa League",     "#378ADD", "direct"},
			{6, 6,   "UEFA Conference League", "#C084FC", "direct"},
			{18, 20, "Rebaixamento",           "#FF4D4D", "direct"},
		},
	}
	Championship = LeagueConfig{
		ID: 40, Name: "Championship", Slug: "championship",
		Tier: 2, CountryCode: ptr("GBR"),
		Transitions: []TransitionDef{
			{1, 2,   "Promoção direta",    "#00C896", "direct"},
			{3, 6,   "Playoffs de acesso", "#FACC15", "play_in"},
			{22, 24, "Rebaixamento",       "#FF4D4D", "direct"},
		},
	}
	FACup = LeagueConfig{
		ID: 45, Name: "FA Cup", Slug: "fa-cup",
		Tier: 1, CountryCode: ptr("GBR"),
		// knockout cup — no league-table transitions
	}

	// ── Itália ────────────────────────────────────────────────────────────────
	SerieA = LeagueConfig{
		ID: 135, Name: "Serie A", Slug: "serie-a",
		Tier: 1, CountryCode: ptr("ITA"),
		Transitions: []TransitionDef{
			{1, 4,   "UEFA Champions League",  "#00C896", "direct"},
			{5, 6,   "UEFA Europa League",     "#378ADD", "direct"},
			{7, 7,   "UEFA Conference League", "#C084FC", "direct"},
			{18, 20, "Rebaixamento",           "#FF4D4D", "direct"},
		},
	}
	SerieB = LeagueConfig{
		ID: 136, Name: "Serie B", Slug: "serie-b",
		Tier: 2, CountryCode: ptr("ITA"),
		Transitions: []TransitionDef{
			{1, 2,   "Promoção direta",    "#00C896", "direct"},
			{3, 8,   "Playoffs de acesso", "#FACC15", "play_in"},
			{17, 20, "Rebaixamento",       "#FF4D4D", "direct"},
		},
	}
	CoppaItalia = LeagueConfig{
		ID: 137, Name: "Coppa Italia", Slug: "coppa-italia",
		Tier: 1, CountryCode: ptr("ITA"),
		// knockout cup — no league-table transitions
	}

	// ── UEFA clubes ───────────────────────────────────────────────────────────
	// 2024+ format: "League Stage - N" (not "Group Stage"). GetRounds() filters
	// "League Stage%" globally; qualifying rounds below are filtered via skip_rounds.
	UCL = LeagueConfig{
		ID: 2, Name: "UEFA Champions League", Slug: "uefa-champions-league",
		Tier: 1, HasGroups: true,
		SkipRoundPrefixes: []string{"1st Qualifying Round", "2nd Qualifying Round", "3rd Qualifying Round", "Play-offs"},
	}
	UEL = LeagueConfig{
		ID: 3, Name: "UEFA Europa League", Slug: "uefa-europa-league",
		Tier: 2, HasGroups: true,
		SkipRoundPrefixes: []string{"1st Qualifying Round", "2nd Qualifying Round", "3rd Qualifying Round", "Play-offs"},
	}
	UECL = LeagueConfig{
		ID: 848, Name: "UEFA Conference League", Slug: "uefa-conference-league",
		Tier: 3, HasGroups: true,
		SkipRoundPrefixes: []string{"1st Qualifying Round", "2nd Qualifying Round", "3rd Qualifying Round", "Play-offs"},
	}

	// ── CONMEBOL ──────────────────────────────────────────────────────────────
	Libertadores = LeagueConfig{
		ID: 13, Name: "Copa Libertadores", Slug: "copa-libertadores",
		Tier: 1, HasGroups: true,
		// "1st/2nd/3rd Round" = qualifying phases before the group stage
		SkipRoundPrefixes: []string{"1st Round", "2nd Round", "3rd Round"},
	}
	SulAmericana = LeagueConfig{
		ID: 11, Name: "Copa Sul-Americana", Slug: "copa-sul-americana",
		Tier: 2, HasGroups: true,
		SkipRoundPrefixes: []string{"1st Round"},
	}

	// ── CONCACAF ──────────────────────────────────────────────────────────────
	// ID confirmed as 16; 26 is the defunct International Champions Cup.
	CONCACAFChampions = LeagueConfig{
		ID: 16, Name: "CONCACAF Champions League", Slug: "concacaf-champions-league",
		Tier: 1, HasGroups: false,
		SkipRoundPrefixes: []string{"1st Round"},
	}

	// ── AFC ───────────────────────────────────────────────────────────────────
	// AFC Elite uses "League Phase West/East - N" rounds (not "Group Stage").
	// GetRounds() filters "League Phase%" globally.
	AFCChampionsElite = LeagueConfig{
		ID: 17, Name: "AFC Champions League Elite", Slug: "afc-champions-league-elite",
		Tier: 1, HasGroups: true,
		SkipRoundPrefixes: []string{"1st Preliminary Round"},
	}
	AFCChampions2 = LeagueConfig{
		ID: 18, Name: "AFC Champions League Two", Slug: "afc-champions-league-two",
		Tier: 2, HasGroups: true,
		SkipRoundPrefixes: []string{"Preliminary Round"},
	}

	// ── CAF ───────────────────────────────────────────────────────────────────
	CAFChampions = LeagueConfig{
		ID: 12, Name: "CAF Champions League", Slug: "caf-champions-league",
		Tier: 1, HasGroups: true,
		SkipRoundPrefixes: []string{"1st Preliminary Round", "2nd Preliminary Round"},
	}

	// ── Internacional ─────────────────────────────────────────────────────────
	// FIFA World Cup 2026 — 48 teams, 12 groups of 4 (Groups A–L).
	WorldCup2026 = LeagueConfig{
		ID: 1, Name: "Copa do Mundo FIFA", Slug: "copa-do-mundo",
		Tier: 0, CountryCode: nil, HasGroups: true,
		// group-stage zones are seeded by importGroupStandings via groupLeagueZones()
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
	workers   int         // concurrent fixture processors (default 1)
	stop      *atomic.Bool // set true externally to halt at next season boundary
}

func NewImporter(client *Client, store *Store, skipStats bool, workers int, stop *atomic.Bool) *Importer {
	if workers <= 0 {
		workers = 1
	}
	return &Importer{client: client, store: store, skipStats: skipStats, workers: workers, stop: stop}
}

// Stopped reports whether a stop has been requested.
func (im *Importer) Stopped() bool {
	return im.stop != nil && im.stop.Load()
}

// ImportSeason fetches and persists all matches (and optionally stats) for one
// season of a league. All writes are upserts — safe to re-run.
// Up to im.workers fixtures are processed concurrently.
func (im *Importer) ImportSeason(ctx context.Context, league LeagueConfig, season int) (SeasonSummary, error) {
	reqsBefore := im.client.RequestCount()
	log := slog.With("league", league.Slug, "season", season)
	log.Info("import season: start", "workers", im.workers)

	stageID, err := im.store.EnsureLeagueSeason(ctx, league, season)
	if err != nil {
		return SeasonSummary{}, fmt.Errorf("ensure season: %w", err)
	}

	// Resolve competition_id once (shared across workers)
	var compID string
	if err := im.store.db.QueryRow(ctx,
		`SELECT competition_id FROM competition_stages WHERE id = $1`, stageID,
	).Scan(&compID); err != nil {
		return SeasonSummary{}, fmt.Errorf("resolve competition_id: %w", err)
	}

	fixtures, err := im.client.Fixtures(ctx, league.ID, season)
	if err != nil {
		return SeasonSummary{}, fmt.Errorf("fetch fixtures: %w", err)
	}
	total := len(fixtures)
	log.Info("fixtures fetched", "count", total)

	var (
		imported   atomic.Int64
		teamsAdded atomic.Int64
	)

	// Background progress ticker — prints a live line every 300ms
	progStop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fmt.Fprintf(os.Stdout, "\r  [%d | %s] %d/%d fixtures │ %d req",
					season, league.Name, imported.Load(), int64(total), im.client.RequestCount())
			case <-progStop:
				return
			}
		}
	}()

	// Concurrent worker pool via errgroup
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(im.workers)

	for _, f := range fixtures {
		f := f // capture loop variable
		eg.Go(func() error {
			if egCtx.Err() != nil {
				return nil // context cancelled — drain remaining
			}
			added, err := im.processFixture(egCtx, f, stageID, compID)
			if err != nil {
				return err
			}
			imported.Add(1)
			teamsAdded.Add(int64(added))
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		close(progStop)
		fmt.Fprintln(os.Stdout)
		return SeasonSummary{}, err
	}
	close(progStop)
	fmt.Fprintf(os.Stdout, "\r  [%d | %s] %d/%d fixtures │ %d req\n",
		season, league.Name, imported.Load(), int64(total), im.client.RequestCount())

	if err := im.store.AggregateSeasonStats(ctx, stageID, season); err != nil {
		return SeasonSummary{}, fmt.Errorf("aggregate season stats: %w", err)
	}

	n := int(imported.Load())
	ta := int(teamsAdded.Load())
	summary := SeasonSummary{
		League:     league.Name,
		Season:     season,
		Imported:   n,
		TeamsAdded: ta,
		Requests:   im.client.RequestCount() - reqsBefore,
	}
	log.Info("import season: complete",
		"imported", n, "teams_added", ta, "requests", summary.Requests)
	return summary, nil
}

// processFixture handles a single fixture: team resolution, optional stats
// fetch, and match upsert. Returns the number of new teams created.
// Safe to call concurrently — all DB writes use ON CONFLICT upserts.
func (im *Importer) processFixture(ctx context.Context, f FixtureItem, stageID, compID string) (teamsAdded int, err error) {
	homeID, newHome, err := im.resolveOrFetch(ctx, f.Teams.Home.ID, f.Teams.Home.Name)
	if err != nil {
		return 0, err
	}
	awayID, newAway, err := im.resolveOrFetch(ctx, f.Teams.Away.ID, f.Teams.Away.Name)
	if err != nil {
		return 0, err
	}
	if newHome {
		teamsAdded++
	}
	if newAway {
		teamsAdded++
	}

	if homeID == "" || awayID == "" {
		return teamsAdded, nil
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
		statsItems, serr := im.client.Statistics(ctx, f.Fixture.ID)
		if serr != nil {
			slog.Warn("stats fetch failed, continuing without stats",
				"fixture_id", f.Fixture.ID, "error", serr)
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
		Round:       f.League.Round,
	}

	if err := im.store.UpsertMatch(ctx, m); err != nil {
		return teamsAdded, fmt.Errorf("upsert fixture %d: %w", f.Fixture.ID, err)
	}
	return teamsAdded, nil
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

// backfillTeamCrest fetches logo from api-football when the DB row has no crest_url.
func (im *Importer) backfillTeamCrest(ctx context.Context, apiID int, name string) {
	teamID, err := im.store.ResolveTeam(ctx, apiID, name)
	if err != nil || teamID == "" {
		return
	}
	teamData, err := im.client.Team(ctx, apiID)
	if err != nil || teamData == nil || teamData.Team.Logo == "" {
		return
	}
	if err := im.store.UpdateCrestIfEmpty(ctx, teamID, teamData.Team.Logo); err != nil {
		slog.Warn("crest backfill failed", "team", name, "api_id", apiID, "error", err)
	}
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
// Transitions (qualification/relegation) defined in league.Transitions are
// seeded into stage_transitions + standing_zones before aggregation runs.
func (im *Importer) ImportStandings(ctx context.Context, league LeagueConfig, season int, force bool) (StandingsSummary, error) {
	summary := StandingsSummary{League: league.Name, Season: season}

	stageID, err := im.store.EnsureLeagueSeason(ctx, league, season)
	if err != nil {
		return summary, fmt.Errorf("ensure season: %w", err)
	}

	// ── Group-stage leagues: fetch standings from api-football directly ──
	// Bypasses the "finished matches" guard — groups are provided by the
	// external API and are valid even before any matches are played.
	if league.HasGroups {
		return im.importGroupStandings(ctx, league, season, stageID, summary)
	}

	// ── Guard (regular leagues only) ──────────────────────────────────────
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

	// ── Regular league: seed transitions/zones then compute from match results ──
	if len(league.Transitions) > 0 {
		if err := im.store.EnsureTransitions(ctx, stageID, league.Transitions); err != nil {
			return summary, fmt.Errorf("ensure transitions: %w", err)
		}
	}

	n, err := im.store.AggregateStandings(ctx, stageID)
	if err != nil {
		return summary, fmt.Errorf("aggregate standings: %w", err)
	}
	summary.Teams = n
	return summary, nil
}

// importGroupStandings fetches pre-computed group standings from api-football
// and persists them. Used for tournaments with an api-football standings
// endpoint (Copa do Mundo, Copa América, UEFA groups, etc.).
func (im *Importer) importGroupStandings(
	ctx context.Context,
	league LeagueConfig,
	season int,
	stageID string,
	summary StandingsSummary,
) (StandingsSummary, error) {
	// Seed group zones once
	zones := groupLeagueZones(league.ID)
	if len(zones) > 0 {
		if err := im.store.EnsureGroupZones(ctx, stageID, zones); err != nil {
			return summary, fmt.Errorf("ensure group zones: %w", err)
		}
	}

	groups, err := im.client.GroupStandings(ctx, league.ID, season)
	if err != nil {
		return summary, fmt.Errorf("fetch group standings: %w", err)
	}
	if len(groups) == 0 {
		summary.Skipped = true
		summary.Reason = "api-football returned no standings yet — tournament may not have started"
		return summary, nil
	}

	// Flatten into group rows and ranking rows separately.
	// Groups A-L go through the full upsert.
	// "Ranking of third-placed teams" only updates wc_rank — it must NOT
	// overwrite the group_name / rank_in_group of teams already in their groups.
	var groupRows []GroupTeamStanding
	var rankingRows []GroupTeamStanding
	for _, group := range groups {
		for _, t := range group {
			gf := 0
			ga := 0
			if t.All.Goals.Home != nil {
				gf = *t.All.Goals.Home
			}
			if t.All.Goals.Away != nil {
				ga = *t.All.Goals.Away
			}
			form := make([]string, 0, len(t.Form))
			for _, c := range t.Form {
				switch c {
				case 'W':
					form = append(form, "W")
				case 'D':
					form = append(form, "D")
				case 'L':
					form = append(form, "L")
				}
			}
			row := GroupTeamStanding{
				GroupName:    t.Group,
				RankInGroup:  t.Rank,
				TeamAPIID:    t.Team.ID,
				TeamName:     t.Team.Name,
				Played:       t.All.Played,
				Wins:         t.All.Win,
				Draws:        t.All.Draw,
				Losses:       t.All.Lose,
				GoalsFor:     gf,
				GoalsAgainst: ga,
				Points:       t.Points,
				Form:         form,
			}
			if t.Group == "Ranking of third-placed teams" {
				rankingRows = append(rankingRows, row)
			} else {
				groupRows = append(groupRows, row)
			}
		}
	}

	seenCrest := make(map[int]struct{})
	for _, rows := range [][]GroupTeamStanding{groupRows, rankingRows} {
		for _, r := range rows {
			if _, ok := seenCrest[r.TeamAPIID]; ok {
				continue
			}
			seenCrest[r.TeamAPIID] = struct{}{}
			im.backfillTeamCrest(ctx, r.TeamAPIID, r.TeamName)
		}
	}

	n, err := im.store.UpsertGroupStandings(ctx, stageID, groupRows)
	if err != nil {
		return summary, fmt.Errorf("upsert group standings: %w", err)
	}
	summary.Teams = n

	// Update wc_rank for 3rd-place teams — sequential 1..n after stable sort.
	merged := buildThirdPlaceRanking(rankingRows, groupRows)
	if len(merged) > 0 {
		assignSequentialWCRanks(merged)
		if err := im.store.UpdateWCRanks(ctx, stageID, merged); err != nil {
			return summary, fmt.Errorf("update wc_ranks: %w", err)
		}
	}

	return summary, nil
}

// ─── Standing zones per league ────────────────────────────────────────────────
// Regular-league zones are now defined inline in each LeagueConfig.Transitions
// and seeded via EnsureTransitions(). Only group-stage zones remain here because
// they require a different scope ('group' vs 'overall') and aren't linked to
// outbound stage_transitions in the same way.

// WorldCupGroupZones are the per-group zones for Copa do Mundo 2026 (48 teams,
// 12 groups of 4). Top 2 advance automatically; 8 best 3rd-place also advance.
var WorldCupGroupZones = []ZoneDef{
	{Name: "Classificados", From: 1, To: 2, Color: "#00C896"},
	{Name: "Possível Classificação", From: 3, To: 3, Color: "#FACC15"},
	{Name: "Eliminados", From: 4, To: 4, Color: "#FF4D4D"},
}

// groupLeagueZones returns group-scoped zones for group-stage competitions.
// These are applied against rank_in_group, not rank_overall.
func groupLeagueZones(leagueID int) []ZoneDef {
	switch leagueID {
	case 1: // FIFA World Cup
		return WorldCupGroupZones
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

// ProcessOneMatchEvents fetches and stores events for a single match.
// Returns ErrQuotaExceeded when the daily api-football quota is exhausted so
// callers (worker pools) can propagate the terminal condition immediately.
// All other transient errors are logged and swallowed — the match is left with
// events_fetched=false so a future run can retry.
func (im *Importer) ProcessOneMatchEvents(ctx context.Context, m MatchWork) (eventsStored int, err error) {
	// Build api-football team ID → internal team UUID map for this match
	teamMap := map[int]string{}
	for _, internalID := range []string{m.HomeTeam, m.AwayTeam} {
		extStr, err := im.store.GetTeamExternalID(ctx, internalID)
		if err != nil || extStr == "" {
			continue
		}
		apiID, err := strconv.Atoi(extStr)
		if err != nil {
			continue
		}
		teamMap[apiID] = internalID
	}

	apiEvents, err := im.client.Events(ctx, m.FixtureID)
	if err != nil {
		if err == ErrQuotaExceeded || err == ErrRateLimited {
			return 0, err
		}
		slog.Warn("events fetch failed — skipping", "fixture_id", m.FixtureID, "error", err)
		return 0, nil
	}

	var rows []EventRow
	for _, ev := range apiEvents {
		evType := mapEventType(ev.Type, ev.Detail)
		if evType == "" {
			continue // VAR, unknown
		}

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

		var athleteID *string
		if ev.Player.ID != nil && *ev.Player.ID > 0 && ev.Player.Name != "" {
			aid, err := im.store.EnsureAthlete(ctx, *ev.Player.ID, ev.Player.Name, teamID)
			if err != nil {
				slog.Warn("ensure athlete failed", "name", ev.Player.Name, "error", err)
			} else {
				athleteID = &aid
			}
		}

		payload := map[string]any{"detail": ev.Detail}
		if ev.Player.Name != "" {
			payload["player_name"] = ev.Player.Name
		}
		if ev.Assist.ID != nil && *ev.Assist.ID > 0 && ev.Assist.Name != "" {
			assistID, err := im.store.EnsureAthlete(ctx, *ev.Assist.ID, ev.Assist.Name, teamID)
			if err == nil {
				payload["assist_name"] = ev.Assist.Name
				payload["assist_id"] = assistID
			}
		}

		rows = append(rows, EventRow{
			MatchID:   m.MatchID,
			AthleteID: athleteID,
			TeamID:    teamID,
			Type:      evType,
			Elapsed:   ev.Time.Elapsed,
			Extra:     ev.Time.Extra,
			Payload:   payload,
		})
	}

	if err := im.store.SaveMatchEvents(ctx, rows); err != nil {
		slog.Warn("save events failed — skipping", "match_id", m.MatchID, "error", err)
		return 0, nil
	}
	if err := im.store.MarkEventsFetched(ctx, m.MatchID); err != nil {
		slog.Warn("mark events_fetched failed", "match_id", m.MatchID, "error", err)
	}
	return len(rows), nil
}

// ImportMatchEvents fetches and stores events for every finished match in a
// league season that has not yet been event-imported (events_fetched = false).
// Each match uses one API request. Safe to re-run — already-fetched matches
// are skipped via the events_fetched flag.
func (im *Importer) ImportMatchEvents(ctx context.Context, league LeagueConfig, season int) (EventsSummary, error) {
	reqsBefore := im.client.RequestCount()
	summary := EventsSummary{League: league.Name, Season: season}

	stageID, err := im.store.EnsureLeagueSeason(ctx, league, season)
	if err != nil {
		return summary, fmt.Errorf("ensure season: %w", err)
	}

	// Collect finished matches with their api-football fixture ID
	dbRows, err := im.store.db.Query(ctx, `
		SELECT id, external_id, home_team_id, away_team_id, events_fetched
		FROM matches
		WHERE stage_id = $1 AND status = 'finished' AND external_id LIKE 'apifootball:%'
		ORDER BY scheduled_at ASC
	`, stageID)
	if err != nil {
		return summary, err
	}
	defer dbRows.Close()

	type entry struct {
		work    MatchWork
		fetched bool
	}

	var matches []entry
	for dbRows.Next() {
		var e entry
		var extID string
		if err := dbRows.Scan(&e.work.MatchID, &extID, &e.work.HomeTeam, &e.work.AwayTeam, &e.fetched); err != nil {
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
		e.work.FixtureID = fid
		matches = append(matches, e)
	}
	if err := dbRows.Err(); err != nil {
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

		n, err := im.ProcessOneMatchEvents(ctx, m.work)
		if err == ErrQuotaExceeded {
			fmt.Fprintln(os.Stdout)
			return summary, ErrQuotaExceeded
		}
		if err != nil {
			continue
		}
		summary.EventsSaved += n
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

// ─── Live polling ──────────────────────────────────────────────────────────────

// LiveSummary is returned by one tick of PollLive.
type LiveSummary struct {
	Fixtures int
	Updated  int
}

// PollLive fetches all currently live fixtures from api-football (/fixtures?live=all),
// upserts score + clock + status into the DB, and returns a summary.
// Intended to be called in a tight loop (every 30s) from a long-running process.
func (im *Importer) PollLive(ctx context.Context) (LiveSummary, error) {
	fixtures, err := im.client.LiveFixtures(ctx)
	if err != nil {
		return LiveSummary{}, fmt.Errorf("live fixtures: %w", err)
	}

	var updated int
	for _, f := range fixtures {
		stageID, compID, err := im.store.StageAndCompForFixture(ctx, f.Fixture.ID)
		if err != nil || stageID == "" {
			// Match not yet in DB — skip; will be imported on next full fixtures run.
			continue
		}
		// processFixture updates status/score/clock; force skipStats=true since
		// mid-game stats are noisy and we save that quota for post-match.
		saved := im.skipStats
		im.skipStats = true
		_, err = im.processFixture(ctx, f, stageID, compID)
		im.skipStats = saved
		if err != nil {
			slog.Warn("live: processFixture failed", "fixture_id", f.Fixture.ID, "err", err)
			continue
		}
		updated++
	}
	return LiveSummary{Fixtures: len(fixtures), Updated: updated}, nil
}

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
