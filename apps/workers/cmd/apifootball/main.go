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
//	# Import match events (goals, cards) for already-imported seasons:
//	apifootball --mode=events --from=2010 --to=2016
//
//	# Recompute athlete_season_stats from existing match_events (no API calls):
//	apifootball --mode=rebuild-stats
//
//	# Estimate API quota before importing:
//	apifootball --mode=estimate --from=2012 --to=2026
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
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/workers/apifootball"
	"github.com/scout-app/workers/events"
)

func main() {
	var (
		mode      = flag.String("mode", "historical", "historical | events | standings | rebuild-stats | estimate")
		season    = flag.Int("season", 0, "single season to import (overrides --from/--to)")
		from      = flag.Int("from", 2012, "first season of a range")
		to        = flag.Int("to", time.Now().Year(), "last season of a range (inclusive)")
		skipStats = flag.Bool("skip-stats", false, "skip per-match statistics API calls (saves quota)")
		leagueIDs = flag.String("leagues", "71", "comma-separated api-football league IDs (71=Série A, 73=Copa do Brasil)")
		rate      = flag.Int("rate", 30, "API requests per minute (30 for Pro plan, 10 for Free)")
		force     = flag.Bool("force", false, "for --mode=standings: skip the events-fetched guard")
	)
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	apiKey := mustEnv("API_FOOTBALL_KEY")
	dbURL := mustEnv("DATABASE_URL")

	leagues := resolveLeagues(*leagueIDs)
	fromYear, toYear := resolveRange(*season, *from, *to)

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
	imp := apifootball.NewImporter(client, store, *skipStats, &stop)

	startTime := time.Now()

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
		// Rebuild stats from all stored events
		fmt.Printf("\nRebuilding athlete_season_stats…\n")
		w := events.New(db)
		if err := w.RebuildFromDB(ctx); err != nil {
			slog.Error("rebuild stats failed", "error", err)
			os.Exit(1)
		}

		elapsed := time.Since(startTime).Round(time.Second)
		fmt.Printf("\n── events import complete ──\n")
		fmt.Printf("   total events   : %d\n", totalEvents)
		fmt.Printf("   total requests : %d\n", client.RequestCount())
		fmt.Printf("   elapsed        : %s\n", elapsed)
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
	case 71:
		return apifootball.BrasileiraoSerieA
	case 73:
		return apifootball.CopaDoBrasil
	default:
		return apifootball.LeagueConfig{
			ID:   id,
			Name: fmt.Sprintf("League %d", id),
			Slug: fmt.Sprintf("league-%d", id),
			Tier: 1,
		}
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "error: environment variable %s is required\n", key)
		os.Exit(1)
	}
	return v
}
