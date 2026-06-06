package apifootball

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// matchNS is the UUID v5 namespace used to derive deterministic match IDs
// from api-football fixture IDs, so re-running the importer is idempotent.
var matchNS = uuid.MustParse("a1b2c3d4-e5f6-7890-abcd-ef1234567890")

// fixtureUUID returns a deterministic UUID for an api-football fixture.
func fixtureUUID(fixtureID int) string {
	return uuid.NewSHA1(matchNS, []byte(fmt.Sprintf("apifootball:fixture:%d", fixtureID))).String()
}

// Store handles all DB writes for the apifootball importer.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// ─── Season scaffolding ────────────────────────────────────────────────────────

const footballSportID = "a0000000-0000-0000-0000-000000000001"

// EnsureLeagueSeason upserts the competition + main league stage for a given
// season and returns the stage UUID. Safe to call multiple times.
func (s *Store) EnsureLeagueSeason(ctx context.Context, leagueName, slug string, season, tier int, countryCode *string) (stageID string, err error) {
	// Deterministic competition ID: namespace hash of slug+season
	compNS := uuid.MustParse("b0000000-1234-5678-abcd-000000000000")
	compID := uuid.NewSHA1(compNS, []byte(fmt.Sprintf("%s:%d", slug, season))).String()

	var cc any = nil
	if countryCode != nil {
		cc = *countryCode
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO competitions
			(id, sport_id, name, slug, season, tier, country_code, structure_config)
		VALUES ($1, $2, $3, $4, $5, $6, $7, '{}')
		ON CONFLICT (slug, season) DO NOTHING
	`, compID, footballSportID, leagueName, slug, season, tier, cc)
	if err != nil {
		return "", fmt.Errorf("upsert competition: %w", err)
	}

	// Re-fetch id in case it already existed with a different UUID
	err = s.db.QueryRow(ctx,
		`SELECT id FROM competitions WHERE slug = $1 AND season = $2`,
		slug, season,
	).Scan(&compID)
	if err != nil {
		return "", fmt.Errorf("fetch competition id: %w", err)
	}

	stageNS := uuid.MustParse("c0000000-1234-5678-abcd-000000000000")
	stageID = uuid.NewSHA1(stageNS, []byte(compID+":main")).String()

	_, err = s.db.Exec(ctx, `
		INSERT INTO competition_stages
			(id, competition_id, name, slug, stage_type, "order")
		VALUES ($1, $2, $3, 'main', 'league', 1)
		ON CONFLICT (competition_id, slug) DO NOTHING
	`, stageID, compID, fmt.Sprintf("%s %d", leagueName, season))
	if err != nil {
		return "", fmt.Errorf("upsert stage: %w", err)
	}

	// Re-fetch in case it already existed
	err = s.db.QueryRow(ctx,
		`SELECT id FROM competition_stages WHERE competition_id = $1 AND slug = 'main'`,
		compID,
	).Scan(&stageID)
	return stageID, err
}

// ─── Team resolution ───────────────────────────────────────────────────────────

// ResolveTeam finds our internal team UUID for an api-football team.
// Resolution order:
//  1. external_ids->>'apifootball' = apiTeamID
//  2. Normalized name match (strips accents, lowercases, removes common suffixes)
//
// Returns "" if no match found.
func (s *Store) ResolveTeam(ctx context.Context, apiTeamID int, name string) (string, error) {
	var id string

	// 1. Exact external ID match
	err := s.db.QueryRow(ctx,
		`SELECT id FROM teams WHERE (external_ids->>'apifootball')::int = $1`,
		apiTeamID,
	).Scan(&id)
	if err == nil {
		return id, nil
	}

	// 2. Normalized name match
	norm := normalizeName(name)
	rows, err := s.db.Query(ctx, `SELECT id, name FROM teams WHERE sport_id = $1`, footballSportID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	for rows.Next() {
		var tid, tname string
		if err := rows.Scan(&tid, &tname); err != nil {
			return "", err
		}
		if normalizeName(tname) == norm {
			return tid, nil
		}
	}
	return "", nil
}

// normalizeName lowercases, strips diacritics and common club suffixes for fuzzy matching.
func normalizeName(s string) string {
	// strip diacritics
	t := transform.Chain(norm.NFD, transform.RemoveFunc(func(r rune) bool {
		return unicode.Is(unicode.Mn, r)
	}), norm.NFC)
	result, _, _ := transform.String(t, strings.ToLower(s))

	// remove common suffixes that vary between sources
	for _, suffix := range []string{" fc", " sc", " ec", " ac", " cf", " sport", " club"} {
		result = strings.TrimSuffix(result, suffix)
	}
	return strings.TrimSpace(result)
}

// ─── Match upsert ──────────────────────────────────────────────────────────────

type MatchRow struct {
	ID          string
	SportID     string
	CompID      string
	StageID     string
	HomeTeamID  string
	AwayTeamID  string
	ScheduledAt time.Time
	Status      string
	Score       map[string]any
	Clock       map[string]any
	Stats       map[string]any
	ExternalID  string
}

// UpsertMatch inserts or updates a match record.
// Uses ON CONFLICT (id) DO UPDATE so re-running is safe.
func (s *Store) UpsertMatch(ctx context.Context, m MatchRow) error {
	scoreJSON, _ := json.Marshal(m.Score)
	clockJSON, _ := json.Marshal(m.Clock)
	statsJSON, _ := json.Marshal(m.Stats)

	_, err := s.db.Exec(ctx, `
		INSERT INTO matches
			(id, sport_id, competition_id, stage_id,
			 home_team_id, away_team_id, scheduled_at, status,
			 score, clock, stats, external_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (id) DO UPDATE SET
			status       = EXCLUDED.status,
			score        = EXCLUDED.score,
			clock        = EXCLUDED.clock,
			stats        = CASE
				WHEN EXCLUDED.stats::text <> '{}'
				THEN EXCLUDED.stats
				ELSE matches.stats
			END
	`,
		m.ID, m.SportID, m.CompID, m.StageID,
		m.HomeTeamID, m.AwayTeamID, m.ScheduledAt, m.Status,
		scoreJSON, clockJSON, statsJSON, m.ExternalID,
	)
	return err
}

// ─── Season stats aggregation ──────────────────────────────────────────────────

// AggregateSeasonStats computes team_season_stats from all finished matches
// in a stage and upserts the results. Called once after all matches are imported.
func (s *Store) AggregateSeasonStats(ctx context.Context, stageID string, season int) error {
	// Build aggregated stats from match records
	rows, err := s.db.Query(ctx, `
		WITH home AS (
			SELECT
				competition_id,
				home_team_id AS team_id,
				COUNT(*)                                                 AS played,
				SUM(CASE WHEN (score->>'home')::int > (score->>'away')::int THEN 1 ELSE 0 END) AS wins,
				SUM(CASE WHEN (score->>'home')::int = (score->>'away')::int THEN 1 ELSE 0 END) AS draws,
				SUM(CASE WHEN (score->>'home')::int < (score->>'away')::int THEN 1 ELSE 0 END) AS losses,
				SUM((score->>'home')::int) AS gf,
				SUM((score->>'away')::int) AS gc
			FROM matches
			WHERE stage_id = $1 AND status = 'finished'
			GROUP BY competition_id, home_team_id
		),
		away AS (
			SELECT
				competition_id,
				away_team_id AS team_id,
				COUNT(*)                                                 AS played,
				SUM(CASE WHEN (score->>'away')::int > (score->>'home')::int THEN 1 ELSE 0 END) AS wins,
				SUM(CASE WHEN (score->>'away')::int = (score->>'home')::int THEN 1 ELSE 0 END) AS draws,
				SUM(CASE WHEN (score->>'away')::int < (score->>'home')::int THEN 1 ELSE 0 END) AS losses,
				SUM((score->>'away')::int) AS gf,
				SUM((score->>'home')::int) AS gc
			FROM matches
			WHERE stage_id = $1 AND status = 'finished'
			GROUP BY competition_id, away_team_id
		),
		combined AS (
			SELECT competition_id, team_id,
				SUM(played) AS played,
				SUM(wins)   AS wins,
				SUM(draws)  AS draws,
				SUM(losses) AS losses,
				SUM(gf)     AS gf,
				SUM(gc)     AS gc
			FROM (SELECT * FROM home UNION ALL SELECT * FROM away) t
			GROUP BY competition_id, team_id
		)
		SELECT competition_id, team_id, played, wins, draws, losses, gf, gc,
			wins*3 + draws AS points
		FROM combined
	`, stageID)
	if err != nil {
		return fmt.Errorf("aggregate stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var compID, teamID string
		var played, wins, draws, losses, gf, gc, points int
		if err := rows.Scan(&compID, &teamID, &played, &wins, &draws, &losses, &gf, &gc, &points); err != nil {
			return err
		}
		basic, _ := json.Marshal(map[string]int{
			"played": played, "wins": wins, "draws": draws, "losses": losses,
			"goals_for": gf, "goals_against": gc, "points": points,
		})
		_, err := s.db.Exec(ctx, `
			INSERT INTO team_season_stats
				(team_id, competition_id, season, basic_stats)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (team_id, competition_id, season) DO UPDATE SET
				basic_stats = EXCLUDED.basic_stats
		`, teamID, compID, season, basic)
		if err != nil {
			return fmt.Errorf("upsert team_season_stats: %w", err)
		}
	}
	return rows.Err()
}
