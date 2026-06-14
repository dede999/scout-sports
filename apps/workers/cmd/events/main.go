// events fetches match events (goals, cards, subs) for every finished match
// in the database that has not yet been event-imported (events_fetched = false).
//
// 14 concurrent workers share a single rate-limited api-football client.
// When any worker receives ErrQuotaExceeded the quota flag is set and all
// workers stop after their current request, preserving the remaining daily quota.
// Workers also stop naturally when the work channel is drained.
//
// Usage:
//
//	events --db=postgres://... --api-key=... [--workers=14]
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/workers/apifootball"
)

func main() {
	dbURL := flag.String("db", os.Getenv("DATABASE_URL"), "PostgreSQL connection string")
	apiKey := flag.String("api-key", os.Getenv("API_FOOTBALL_KEY"), "api-football API key")
	numWorkers := flag.Int("workers", 14, "number of concurrent workers")
	flag.Parse()

	if *dbURL == "" {
		fmt.Fprintln(os.Stderr, "error: --db or DATABASE_URL required")
		os.Exit(1)
	}
	if *apiKey == "" {
		fmt.Fprintln(os.Stderr, "error: --api-key or API_FOOTBALL_KEY required")
		os.Exit(1)
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, *dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db connect: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Rate: 14 workers × ~4s gap = ~3.5 req/s ≈ 210 req/min — within the 450 req/min paid limit.
	// Free plan is 10 req/min, so set --workers=1 there.
	client := apifootball.NewClient(*apiKey, 450)
	store := apifootball.NewStore(pool)

	var stopFlag atomic.Bool
	importer := apifootball.NewImporter(client, store, true, 1, &stopFlag)

	matches, err := store.UnprocessedEventMatches(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "query unprocessed matches: %v\n", err)
		os.Exit(1)
	}
	if len(matches) == 0 {
		fmt.Println("no unprocessed matches — nothing to do")
		return
	}
	fmt.Printf("fetching events for %d matches with %d workers\n", len(matches), *numWorkers)

	work := make(chan apifootball.MatchWork, 50)

	// Producer: fill channel then close so workers drain naturally
	go func() {
		defer close(work)
		for _, m := range matches {
			work <- m
		}
	}()

	var (
		wg          sync.WaitGroup
		totalEvents atomic.Int64
		processed   atomic.Int64
		quotaDone   atomic.Bool
	)

	for i := 0; i < *numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for m := range work {
				if quotaDone.Load() {
					return
				}
				n, err := importer.ProcessOneMatchEvents(ctx, m)
				if err == apifootball.ErrQuotaExceeded {
					quotaDone.Store(true)
					slog.Warn("quota exceeded — worker stopping", "worker", workerID)
					return
				}
				if err != nil {
					slog.Warn("worker error", "worker", workerID, "match_id", m.MatchID, "error", err)
					continue
				}
				totalEvents.Add(int64(n))
				done := processed.Add(1)
				fmt.Printf("\r  %d/%d matches processed │ %d events │ %d req",
					done, int64(len(matches)), totalEvents.Load(), client.RequestCount())
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("\n\ndone: %d/%d matches, %d events, %d API requests\n",
		processed.Load(), int64(len(matches)), totalEvents.Load(), client.RequestCount())

	if quotaDone.Load() {
		fmt.Println("stopped early: daily quota exhausted — re-run tomorrow")
		os.Exit(2)
	}
}
