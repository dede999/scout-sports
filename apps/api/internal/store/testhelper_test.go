package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// testPool is the shared pool for all store integration tests.
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	ctr, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("scout_test"),
		postgres.WithUsername("scout"),
		postgres.WithPassword("scout"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		panic("start postgres container: " + err.Error())
	}
	defer testcontainers.TerminateContainer(ctr)

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic("postgres DSN: " + err.Error())
	}

	testPool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		panic("pgxpool.New: " + err.Error())
	}
	defer testPool.Close()

	if err := waitForDB(ctx, testPool); err != nil {
		panic("postgres ping: " + err.Error())
	}

	if err := applyMigrations(ctx, testPool); err != nil {
		panic("migrations: " + err.Error())
	}

	return m.Run()
}

func waitForDB(ctx context.Context, pool *pgxpool.Pool) error {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if err := pool.Ping(ctx); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("postgres not ready after 30s")
}

// cleanupTables registers a t.Cleanup that DELETEs all rows from the given
// tables. List tables in reverse foreign-key order (dependents first).
func cleanupTables(t *testing.T, tables ...string) {
	t.Helper()
	t.Cleanup(func() {
		ctx := context.Background()
		for _, tbl := range tables {
			if _, err := testPool.Exec(ctx, "DELETE FROM "+tbl); err != nil {
				t.Logf("cleanup %s: %v", tbl, err)
			}
		}
	})
}

// migrationsDir resolves the db/migrations path relative to this source file.
func migrationsDir() string {
	_, f, _, _ := runtime.Caller(0)
	// apps/api/internal/store → up 4 → project root → db/migrations
	return filepath.Join(filepath.Dir(f), "..", "..", "..", "..", "db", "migrations")
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	dir := migrationsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read migrations dir %s: %w", dir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("read %s: %w", f, err)
		}
		sql := gooseUpSQL(string(raw))
		if strings.TrimSpace(sql) == "" {
			continue
		}
		if _, err := pool.Exec(ctx, sql); err != nil {
			return fmt.Errorf("apply %s: %w", filepath.Base(f), err)
		}
	}
	return nil
}

// gooseUpSQL extracts only the Up section from a goose migration file.
func gooseUpSQL(raw string) string {
	var sb strings.Builder
	inUp := false
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "-- +goose Up"):
			inUp = true
		case strings.HasPrefix(trimmed, "-- +goose Down"):
			return sb.String()
		case !inUp:
			continue
		case strings.HasPrefix(trimmed, "-- +goose StatementBegin"),
			strings.HasPrefix(trimmed, "-- +goose StatementEnd"):
			continue
		default:
			sb.WriteString(line)
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

// stripGooseMarkers removes goose directive comment lines so the remaining SQL
// can be executed as a single Exec call. Deprecated: use gooseUpSQL instead.
func stripGooseMarkers(sql string) string {
	var sb strings.Builder
	for _, line := range strings.Split(sql, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "-- +goose") {
			continue
		}
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	return sb.String()
}
