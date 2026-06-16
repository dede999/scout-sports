// apifootball imports historical and live match data from api-football.com
// into the Scout database.
//
// Usage:
//
//	# Import a single past season (results + stats):
//	apifootball --mode=historical --season=2024
//
//	# Import a range of seasons (results only, saves API quota):
//	apifootball --mode=historical --from=2012 --to=2023 --skip-stats
//
//	# Import multiple leagues for a range:
//	apifootball --leagues=39,135 --mode=historical --from=2018 --to=2024 --skip-stats
//
//	# Import match events (goals, cards) for already-imported seasons:
//	apifootball --mode=events --from=2010 --to=2016
//
//	# Fill events for ALL unprocessed matches across every league (newest first):
//	apifootball --mode=events-all --rate=450 --workers=14
//
//	# Show api-football plan tiers and the --rate value to use for each:
//	apifootball --mode=plan-info
//
//	# Recompute athlete_season_stats from existing match_events (no API calls):
//	apifootball --mode=rebuild-stats
//
//	# Estimate API quota before importing:
//	apifootball --mode=estimate --from=2012 --to=2026
//
//	# Copa do Mundo 2026 — fixtures + group standings from api-football:
//	apifootball --leagues=1 --mode=historical --season=2026
//	apifootball --leagues=1 --mode=standings --season=2026
//
// League IDs:
//
//	Brasil:
//	  71   Brasileirão Série A
//	  73   Copa do Brasil
//
//	Inglaterra:
//	  39   Premier League
//	  40   Championship
//	  45   FA Cup
//
//	Itália:
//	  135  Serie A
//	  136  Serie B
//	  137  Coppa Italia
//
//	Internacional:
//	  1    FIFA World Cup (HasGroups=true — standings from API, not computed)
//
// Environment variables:
//
//	API_FOOTBALL_KEY  api-football API key (required)
//	DATABASE_URL      PostgreSQL connection string
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/workers/apifootball"
	"github.com/scout-app/workers/events"
)

func main() {
	var (
		mode      = flag.String("mode", "historical", "historical | events | events-all | standings | rebuild-stats | estimate | live | plan-info")
		season    = flag.Int("season", 0, "single season to import (overrides --from/--to)")
		from      = flag.Int("from", 2012, "first season of a range")
		to        = flag.Int("to", time.Now().Year(), "last season of a range (inclusive)")
		skipStats = flag.Bool("skip-stats", false, "skip per-match statistics API calls (saves quota)")
		leagueIDs = flag.String("leagues", "", "comma-separated api-football league IDs (omit for interactive picker)")
		rate      = flag.Int("rate", 30, "API requests per minute — see --mode=plan-info for values per plan tier")
		workers   = flag.Int("workers", 15, "concurrent fixture processors (default 15)")
		force     = flag.Bool("force", false, "for --mode=standings: skip the events-fetched guard")
	)
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	apiKey := mustEnv("API_FOOTBALL_KEY")
	dbURL := mustEnv("DATABASE_URL")

	var leagues []apifootball.LeagueConfig
	noLeaguePicker := *mode == "rebuild-stats" || *mode == "events-all"
	if !noLeaguePicker && *leagueIDs == "" {
		var err error
		leagues, err = selectLeagues()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		leagues = resolveLeagues(*leagueIDs)
	}
	fromYear, toYear := resolveRange(*season, *from, *to)

	// ─── Plan info (no API/DB needed) ────────────────────────────────────────
	if *mode == "plan-info" {
		fmt.Println(planInfoText())
		return
	}

	// ─── Estimate mode ────────────────────────────────────────────────────────
	if *mode == "estimate" {
		matchesPerSeason := 380
		totalReqs := 0
		for _, league := range leagues {
			fmt.Printf("\n── %s (id %d) ──\n", league.Name, league.ID)
			for y := fromYear; y <= toYear; y++ {
				line := apifootball.QuotaForSeason(y, matchesPerSeason, !*skipStats)
				fmt.Println(" ", line)
				totalReqs += apifootball.EstimateRequests(matchesPerSeason, !*skipStats)
			}
		}
		mins := float64(totalReqs) / float64(*rate)
		fmt.Printf("\nTotal: %d seasons × %d leagues = ~%d req — ~%.0f min at %d req/min\n",
			toYear-fromYear+1, len(leagues), totalReqs, mins, *rate)
		return
	}

	// ─── Shared setup ────────────────────────────────────────────────────────
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Ctrl+C / SIGTERM → finish current season, then stop
	var stop atomic.Bool
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Fprintln(os.Stderr, "\nstop requested — finishing current season then halting")
		stop.Store(true)
	}()

	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// ─── Rebuild stats (no API calls) ────────────────────────────────────────
	if *mode == "rebuild-stats" {
		fmt.Println("Rebuilding athlete_season_stats from match_events…")
		w := events.New(db)
		if err := w.RebuildFromDB(ctx); err != nil {
			slog.Error("rebuild failed", "error", err)
			os.Exit(1)
		}
		fmt.Println("Done.")
		return
	}

	client := apifootball.NewClient(apiKey, *rate)
	store := apifootball.NewStore(db)
	imp := apifootball.NewImporter(client, store, *skipStats, *workers, &stop)

	fmt.Printf("rate: %d req/min — %s  (run --mode=plan-info for tier details)\n",
		*rate, ratePlanHint(*rate))

	startTime := time.Now()

	// ─── Live polling loop (30s) ──────────────────────────────────────────────
	if *mode == "live" {
		slog.Info("live poller starting", "interval", "30s")
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			summary, err := imp.PollLive(ctx)
			if err != nil {
				slog.Error("live poll failed", "err", err)
			} else {
				slog.Info("live poll", "live_fixtures", summary.Fixtures, "updated", summary.Updated)
			}
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
		}
	}

	// ─── Standings aggregation (no API calls) ────────────────────────────────
	if *mode == "standings" {
		slog.Info("starting standings aggregation",
			"leagues", *leagueIDs, "from", fromYear, "to", toYear, "force", *force)

		for _, league := range leagues {
			for season := fromYear; season <= toYear; season++ {
				if stop.Load() {
					goto standingsDone
				}
				summary, err := imp.ImportStandings(ctx, league, season, *force)
				if err != nil {
					slog.Error("standings failed", "league", league.Slug, "season", season, "error", err)
					os.Exit(1)
				}
				if summary.Skipped {
					fmt.Printf("  ⚠  %d %s — skipped: %s\n", season, league.Name, summary.Reason)
				} else {
					fmt.Printf("  ✓  %d %s — %d teams written\n", season, league.Name, summary.Teams)
				}
			}
		}

	standingsDone:
		elapsed := time.Since(startTime).Round(time.Second)
		fmt.Printf("\n── standings aggregation complete ── elapsed: %s\n", elapsed)
		return
	}

	// ─── Events import ────────────────────────────────────────────────────────
	if *mode == "events" {
		slog.Info("starting event import",
			"leagues", *leagueIDs, "from", fromYear, "to", toYear, "rate_per_min", *rate)

		totalEvents := 0
		for li, league := range leagues {
			for season := fromYear; season <= toYear; season++ {
				if stop.Load() {
					goto eventsDone
				}
				summary, err := imp.ImportMatchEvents(ctx, league, season)
				if err != nil {
					slog.Error("events import failed", "error", err)
					os.Exit(1)
				}
				totalEvents += summary.EventsSaved
				printEventsSummary(summary, client.RequestCount())

				isLast := season == toYear && li == len(leagues)-1
				if !isLast && !stop.Load() {
					nextDesc := nextSeasonDesc(season, toYear, fromYear, li, leagues)
					if !promptContinue(nextDesc) {
						goto eventsDone
					}
				}
			}
		}

	eventsDone:
		// Rebuild athlete_season_stats from all stored events.
		fmt.Printf("\nRebuilding athlete_season_stats…\n")
		w := events.New(db)
		if err := w.RebuildFromDB(ctx); err != nil {
			slog.Error("rebuild stats failed", "error", err)
			os.Exit(1)
		}

		// Auto-recalculate standings for every season that now has all events.
		// The guard inside ImportStandings skips seasons still missing events,
		// so this is safe to run unconditionally after a partial import.
		fmt.Printf("\nRecalculando standings para temporadas com eventos completos…\n")
		standingsWritten := 0
		for _, league := range leagues {
			for season := fromYear; season <= toYear; season++ {
				if stop.Load() {
					break
				}
				ss, err := imp.ImportStandings(ctx, league, season, false)
				if err != nil {
					slog.Warn("standings recalc failed", "league", league.Slug, "season", season, "error", err)
					continue
				}
				if ss.Skipped {
					fmt.Printf("  ⚠  %d %s — standings: %s\n", season, league.Name, ss.Reason)
				} else {
					fmt.Printf("  ✓  %d %s — standings: %d times\n", season, league.Name, ss.Teams)
					standingsWritten += ss.Teams
				}
			}
		}

		elapsed := time.Since(startTime).Round(time.Second)
		fmt.Printf("\n── events import complete ──\n")
		fmt.Printf("   total events   : %d\n", totalEvents)
		fmt.Printf("   standings rows : %d\n", standingsWritten)
		fmt.Printf("   total requests : %d\n", client.RequestCount())
		fmt.Printf("   elapsed        : %s\n", elapsed)
		return
	}

	// ─── events-all: cross-league parallel fill ───────────────────────────────
	// Queries every finished match in the DB with events_fetched=false, newest
	// first. No league picker — works across all imported leagues at once.
	if *mode == "events-all" {
		matches, err := store.UnprocessedEventMatches(ctx)
		if err != nil {
			slog.Error("query unprocessed matches", "error", err)
			os.Exit(1)
		}
		if len(matches) == 0 {
			fmt.Println("no unprocessed matches — nothing to do")
			return
		}
		fmt.Printf("fetching events for %d matches with %d workers\n", len(matches), *workers)

		work := make(chan apifootball.MatchWork, 50)
		go func() {
			defer close(work)
			for _, m := range matches {
				work <- m
			}
		}()

		const (
			rateCooldown    = 65 * time.Second // wait for the 1-min window to reset
			maxRateLimitHits = 5               // stop after this many consecutive 429s
		)

		var (
			wg             sync.WaitGroup
			totalEvents    atomic.Int64
			processed      atomic.Int64
			quotaDone      atomic.Bool
			rateLimitHits  atomic.Int32
		)
		total := int64(len(matches))

		for i := 0; i < *workers; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for m := range work {
					if quotaDone.Load() || stop.Load() {
						return
					}
					n, err := imp.ProcessOneMatchEvents(ctx, m)
					switch err {
					case apifootball.ErrQuotaExceeded:
						quotaDone.Store(true)
						slog.Warn("daily quota exhausted — stopping all workers", "worker", id)
						return
					case apifootball.ErrRateLimited:
						hits := rateLimitHits.Add(1)
						fmt.Printf("\n  [worker %d] rate limited (%d/%d) — cooling down %s then dropping\n",
							id, hits, maxRateLimitHits, rateCooldown)
						if hits >= maxRateLimitHits {
							quotaDone.Store(true)
							slog.Warn("rate limited too many times — stopping all workers", "hits", hits)
						}
						time.Sleep(rateCooldown)
						return // drop this worker; remaining workers continue
					}
					totalEvents.Add(int64(n))
					done := processed.Add(1)
					fmt.Printf("\r  %d/%d │ %-52s │ %d ev │ %d req",
						done, total, m.Label, totalEvents.Load(), client.RequestCount())
				}
			}(i)
		}
		wg.Wait()
		fmt.Printf("\n\ndone: %d/%d matches, %d events, %d API requests — elapsed: %s\n",
			processed.Load(), total, totalEvents.Load(), client.RequestCount(),
			time.Since(startTime).Round(time.Second))

		switch {
		case quotaDone.Load() && rateLimitHits.Load() >= maxRateLimitHits:
			fmt.Println("stopped early: rate limited too many times — try fewer --workers or a lower --rate")
			os.Exit(2)
		case quotaDone.Load():
			fmt.Println("stopped early: daily quota exhausted — re-run tomorrow")
			os.Exit(2)
		}
		return
	}

	// ─── Historical import ────────────────────────────────────────────────────
	slog.Info("starting import",
		"leagues", *leagueIDs,
		"from", fromYear,
		"to", toYear,
		"skip_stats", *skipStats,
		"rate_per_min", *rate,
	)

	totalImported := 0

	for li, league := range leagues {
		for season := fromYear; season <= toYear; season++ {
			if stop.Load() {
				slog.Info("stop requested, halting before season", "season", season)
				goto done
			}

			summary, err := imp.ImportSeason(ctx, league, season)
			if err != nil {
				slog.Error("import failed", "error", err)
				os.Exit(1)
			}
			totalImported += summary.Imported

			printSummary(summary, client.RequestCount())

			isLast := season == toYear && li == len(leagues)-1
			if !isLast && !stop.Load() {
				if !promptContinue(nextSeasonDesc(season, toYear, fromYear, li, leagues)) {
					goto done
				}
			}
		}
	}

done:
	elapsed := time.Since(startTime).Round(time.Second)
	fmt.Printf("\n── import complete ──\n")
	fmt.Printf("   total fixtures : %d\n", totalImported)
	fmt.Printf("   total requests : %d\n", client.RequestCount())
	fmt.Printf("   elapsed        : %s\n", elapsed)
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func printSummary(s apifootball.SeasonSummary, totalReqs int64) {
	fmt.Printf("  ✓  %d %s — %d fixtures", s.Season, s.League, s.Imported)
	if s.TeamsAdded > 0 {
		fmt.Printf(" | %d new teams", s.TeamsAdded)
	}
	fmt.Printf(" | %d req this season | %d req total\n", s.Requests, totalReqs)
}

func printEventsSummary(s apifootball.EventsSummary, totalReqs int64) {
	fmt.Printf("  ✓  %d %s — %d events saved, %d skipped | %d req this season | %d req total\n",
		s.Season, s.League, s.EventsSaved, s.Skipped, s.Requests, totalReqs)
}

func nextSeasonDesc(season, toYear, fromYear, li int, leagues []apifootball.LeagueConfig) string {
	if season < toYear {
		return fmt.Sprintf("%d %s", season+1, leagues[li].Name)
	}
	return fmt.Sprintf("%d %s", fromYear, leagues[li+1].Name)
}

func promptContinue(next string) bool {
	fmt.Printf("Continue to %s? [Y/n]: ", next)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return false
	}
	resp := strings.TrimSpace(strings.ToLower(scanner.Text()))
	return resp == "" || resp == "y" || resp == "yes"
}

func resolveRange(season, from, to int) (int, int) {
	if season > 0 {
		return season, season
	}
	return from, to
}

func resolveLeagues(ids string) []apifootball.LeagueConfig {
	var leagues []apifootball.LeagueConfig
	for _, raw := range strings.Split(ids, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			continue
		}
		leagues = append(leagues, resolveLeague(id))
	}
	if len(leagues) == 0 {
		leagues = append(leagues, apifootball.BrasileiraoSerieA)
	}
	return leagues
}

func resolveLeague(id int) apifootball.LeagueConfig {
	switch id {
	// Brasil
	case 71:
		return apifootball.BrasileiraoSerieA
	case 73:
		return apifootball.CopaDoBrasil
	// Inglaterra
	case 39:
		return apifootball.PremierLeague
	case 40:
		return apifootball.Championship
	case 45:
		return apifootball.FACup
	// Itália
	case 135:
		return apifootball.SerieA
	case 136:
		return apifootball.SerieB
	case 137:
		return apifootball.CoppaItalia
	// Internacional
	case 1:
		return apifootball.WorldCup2026
	default:
		return apifootball.LeagueConfig{
			ID:   id,
			Name: fmt.Sprintf("League %d", id),
			Slug: fmt.Sprintf("league-%d", id),
			Tier: 1,
		}
	}
}

func planInfoText() string {
	return `--rate and --workers for api-football
======================================

  --rate    req/min limit for your plan (check dashboard.api-football.com)
  --workers number of concurrent event fetchers

How to pick --workers:
  The rate limiter is serialised across all workers (one request slot
  every 60/rate seconds). Extra workers beyond ~rate/10 just queue and
  don't help throughput. Rule of thumb:

    rate=10  → workers=1
    rate=30  → workers=3
    rate=450 → workers=14

What happens when quota runs out:
  api-football returns HTTP 200 with an errors.requests body instead of
  429. The binary detects this, stops all workers, and exits with code 2
  so a cron job can distinguish quota-stop from success. Quota resets at
  midnight UTC — re-run tomorrow and it picks up where it left off.
`
}

// ratePlanHint returns a one-line note about the chosen rate.
func ratePlanHint(rate int) string {
	recommended := rate / 10
	if recommended < 1 {
		recommended = 1
	}
	return fmt.Sprintf("%d req/min (recommended --workers=%d)", rate, recommended)
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "error: environment variable %s is required\n", key)
		os.Exit(1)
	}
	return v
}
