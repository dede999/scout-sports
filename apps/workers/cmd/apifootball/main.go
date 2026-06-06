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
//	# Estimate API quota before importing:
//	apifootball --mode=estimate --from=2012 --to=2024
//
// Environment variables:
//
//	APIFOOTBALL_KEY   api-football API key (required)
//	DATABASE_URL      PostgreSQL connection string
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/workers/apifootball"
)

func main() {
	var (
		mode      = flag.String("mode", "historical", "historical | estimate")
		season    = flag.Int("season", 0, "single season to import (overrides --from/--to)")
		from      = flag.Int("from", 2012, "first season of a range")
		to        = flag.Int("to", time.Now().Year()-1, "last season of a range (inclusive)")
		skipStats = flag.Bool("skip-stats", false, "skip per-match statistics API calls (saves quota)")
		league    = flag.Int("league", 71, "api-football league ID (71 = Brasileirão Série A)")
	)
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	apiKey := mustEnv("APIFOOTBALL_KEY")
	dbURL  := mustEnv("DATABASE_URL")

	// ─── Estimate mode: print quota and exit ──────────────────────────────────
	if *mode == "estimate" {
		fromYear, toYear := resolveRange(*season, *from, *to)
		seasons := toYear - fromYear + 1
		matchesPerSeason := 380 // 20-team league, 38 rounds × 10 matches
		for y := fromYear; y <= toYear; y++ {
			fmt.Println(apifootball.QuotaForSeason(y, matchesPerSeason, !*skipStats))
		}
		fmt.Printf("\nTotal: ~%d seasons, ~%d requests\n",
			seasons,
			apifootball.EstimateRequests(seasons*matchesPerSeason, !*skipStats),
		)
		return
	}

	// ─── Historical import ────────────────────────────────────────────────────
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	client := apifootball.NewClient(apiKey)
	store  := apifootball.NewStore(db)
	imp    := apifootball.NewImporter(client, store, *skipStats)

	leagueCfg := resolveLeague(*league)
	fromYear, toYear := resolveRange(*season, *from, *to)

	slog.Info("starting import",
		"league", leagueCfg.Slug,
		"from", fromYear,
		"to", toYear,
		"skip_stats", *skipStats,
	)

	if err := imp.ImportRange(ctx, leagueCfg, fromYear, toYear); err != nil {
		slog.Error("import failed", "error", err)
		os.Exit(1)
	}
	slog.Info("import complete")
}

func resolveRange(season, from, to int) (int, int) {
	if season > 0 {
		return season, season
	}
	return from, to
}

func resolveLeague(id int) apifootball.LeagueConfig {
	switch id {
	case 71:
		return apifootball.BrasileiraoSerieA
	default:
		// Generic fallback — name/slug/tier can be refined later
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
