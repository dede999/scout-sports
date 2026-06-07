package apifootball

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// matchNS is the UUID v5 namespace for deterministic match IDs from api-football fixture IDs.
var matchNS = uuid.MustParse("a1b2c3d4-e5f6-7890-abcd-ef1234567890")

// teamNS is the UUID v5 namespace for teams auto-created from api-football data.
var teamNS = uuid.MustParse("d1000000-0000-5000-8000-000000000000")

// athleteNS is the UUID v5 namespace for athletes auto-created from api-football data.
var athleteNS = uuid.MustParse("e1000000-0000-5000-8000-000000000000")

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
//  1. external_ids->>'apifootball' = apiTeamID  (exact, fast path)
//  2. Normalized name match — on hit, saves the apifootball ID so future
//     lookups use path 1 automatically.
//
// Returns "" when the team is not in the DB at all (caller should auto-fetch).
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
	want := normalizeName(name)
	rows, err := s.db.Query(ctx, `SELECT id, name FROM teams WHERE sport_id = $1`, footballSportID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var candidates []string
	for rows.Next() {
		var tid, tname string
		if err := rows.Scan(&tid, &tname); err != nil {
			return "", err
		}
		if normalizeName(tname) == want {
			// Save the mapping so next run uses path 1
			mapping, _ := json.Marshal(map[string]any{"apifootball": apiTeamID})
			_, _ = s.db.Exec(ctx,
				`UPDATE teams SET external_ids = external_ids || $1::jsonb WHERE id = $2`,
				string(mapping), tid,
			)
			slog.Info("fuzzy team match — external_id saved",
				"api_name", name, "db_name", tname, "api_id", apiTeamID)
			return tid, nil
		}
		candidates = append(candidates, tname)
	}

	slog.Warn("team not found in DB",
		"api_name", name, "api_id", apiTeamID,
		"candidates", strings.Join(candidates, ", "))
	return "", nil
}

// EnsureTeam inserts a team fetched from api-football and returns its UUID.
// Uses a deterministic UUID based on the api-football team ID so re-runs are idempotent.
func (s *Store) EnsureTeam(ctx context.Context, apiTeamID int, name, country, logoURL string) (string, error) {
	teamID := uuid.NewSHA1(teamNS, []byte(fmt.Sprintf("apifootball:team:%d", apiTeamID))).String()
	externalIDs, _ := json.Marshal(map[string]any{"apifootball": apiTeamID})
	colors := `{"primary":"#1C2730","secondary":"#E8EAF0"}`

	_, err := s.db.Exec(ctx, `
		INSERT INTO teams (id, sport_id, name, abbr, colors, crest_url, external_ids)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			external_ids = EXCLUDED.external_ids,
			crest_url    = EXCLUDED.crest_url
	`, teamID, footballSportID, name, abbreviate(name), colors, logoURL, string(externalIDs))
	if err != nil {
		return "", fmt.Errorf("ensure team %q: %w", name, err)
	}
	slog.Info("team created from api-football", "name", name, "api_id", apiTeamID, "id", teamID)
	return teamID, nil
}

// abbreviate returns a ≤3-char uppercase abbreviation from a team name.
func abbreviate(name string) string {
	skip := map[string]bool{"de": true, "do": true, "da": true, "the": true, "of": true, "e": true}
	abbr := ""
	for _, w := range strings.Fields(name) {
		if skip[strings.ToLower(w)] || len(w) == 0 {
			continue
		}
		r := []rune(w)
		abbr += strings.ToUpper(string(r[0]))
		if len([]rune(abbr)) >= 3 {
			break
		}
	}
	if abbr == "" {
		r := []rune(name)
		if len(r) > 3 {
			r = r[:3]
		}
		return strings.ToUpper(string(r))
	}
	return abbr
}

// canonicals maps every known abbreviation / alternate spelling to a single
// shared key so that our DB name and the api-football name resolve to the same
// value even when they differ ("Atlético-MG" ↔ "Atletico Mineiro").
var canonicals = map[string]string{
	// Atlético Mineiro
	"atletico-mg":         "atletico mineiro",
	"atletico mg":         "atletico mineiro",
	// Athletico Paranaense — DB uses "Athletico-PR"; api-football may use either spelling
	"athletico-pr":        "athletico paranaense",
	"athletico pr":        "athletico paranaense",
	"atletico paranaense": "athletico paranaense",
	"atletico-pr":         "athletico paranaense",
	// Atlético Goianiense
	"atletico-go":         "atletico goianiense",
	"atletico go":         "atletico goianiense",
	// Red Bull Bragantino
	"red bull bragantino": "bragantino",
	"rb bragantino":       "bragantino",
	// Vasco da Gama
	"vasco da gama":       "vasco",
}

// normalizeName lowercases, strips diacritics and common club suffixes for fuzzy
// matching, then applies the canonical alias table to handle abbreviations like
// "Atlético-MG" vs "Atletico Mineiro" that refer to the same club.
func normalizeName(s string) string {
	t := transform.Chain(norm.NFD, transform.RemoveFunc(func(r rune) bool {
		return unicode.Is(unicode.Mn, r)
	}), norm.NFC)
	result, _, _ := transform.String(t, strings.ToLower(s))

	for _, suffix := range []string{" fc", " sc", " ec", " ac", " cf", " sport", " club"} {
		result = strings.TrimSuffix(result, suffix)
	}
	result = strings.TrimSpace(result)

	if canonical, ok := canonicals[result]; ok {
		return canonical
	}
	return result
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

// ─── Event storage ─────────────────────────────────────────────────────────────

// EventRow is one event to persist into match_events.
type EventRow struct {
	MatchID   string
	AthleteID *string        // nil when no player ID available
	TeamID    string
	Type      string         // our mapped type (goal, yellow, red, sub…)
	Elapsed   int
	Extra     *int
	Payload   map[string]any // player_name, assist_name, assist_id, detail…
}

// HasEventsFetched returns true when the match's events have already been imported.
func (s *Store) HasEventsFetched(ctx context.Context, matchID string) (bool, error) {
	var v bool
	err := s.db.QueryRow(ctx, `SELECT events_fetched FROM matches WHERE id = $1`, matchID).Scan(&v)
	return v, err
}

// MarkEventsFetched sets events_fetched=true so re-runs skip this match.
func (s *Store) MarkEventsFetched(ctx context.Context, matchID string) error {
	_, err := s.db.Exec(ctx, `UPDATE matches SET events_fetched = true WHERE id = $1`, matchID)
	return err
}

// GetTeamExternalID returns the value of external_ids->>'apifootball' for a team.
func (s *Store) GetTeamExternalID(ctx context.Context, teamID string) (string, error) {
	var v string
	err := s.db.QueryRow(ctx,
		`SELECT COALESCE(external_ids->>'apifootball', '') FROM teams WHERE id = $1`, teamID,
	).Scan(&v)
	return v, err
}

// EnsureAthlete upserts an athlete from api-football player data.
// Uses a deterministic UUID so re-runs are idempotent.
func (s *Store) EnsureAthlete(ctx context.Context, apiPlayerID int, name, teamID string) (string, error) {
	athleteID := uuid.NewSHA1(athleteNS, []byte(fmt.Sprintf("apifootball:player:%d", apiPlayerID))).String()
	extIDs, _ := json.Marshal(map[string]any{"apifootball": apiPlayerID})

	var teamArg any
	if teamID != "" {
		teamArg = teamID
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO athletes (id, sport_id, name, position, external_ids, current_team_id)
		VALUES ($1, $2, $3, '', $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			name            = EXCLUDED.name,
			current_team_id = COALESCE(EXCLUDED.current_team_id, athletes.current_team_id)
	`, athleteID, footballSportID, name, string(extIDs), teamArg)
	if err != nil {
		return "", fmt.Errorf("ensure athlete %q: %w", name, err)
	}
	return athleteID, nil
}

// SaveMatchEvents bulk-inserts events for one match. No-op for an empty slice.
func (s *Store) SaveMatchEvents(ctx context.Context, events []EventRow) error {
	for _, ev := range events {
		payload, _ := json.Marshal(ev.Payload)
		clock, _ := json.Marshal(map[string]any{"elapsed": ev.Elapsed, "extra": ev.Extra})
		_, err := s.db.Exec(ctx, `
			INSERT INTO match_events (match_id, athlete_id, team_id, type, clock_snapshot, payload)
			VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb)
		`, ev.MatchID, ev.AthleteID, ev.TeamID, ev.Type, string(clock), string(payload))
		if err != nil {
			return fmt.Errorf("save event (match %s, type %s): %w", ev.MatchID, ev.Type, err)
		}
	}
	return nil
}

// ─── Standings aggregation ─────────────────────────────────────────────────────

// StandingsCheck returns (finished, missingEvents) for a stage.
// finished    = number of matches with status='finished'
// missingEvents = finished matches where events_fetched=false
func (s *Store) StandingsCheck(ctx context.Context, stageID string) (finished, missingEvents int, err error) {
	err = s.db.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'finished'),
			COUNT(*) FILTER (WHERE status = 'finished' AND NOT events_fetched)
		FROM matches
		WHERE stage_id = $1
	`, stageID).Scan(&finished, &missingEvents)
	return
}

// ZoneDef describes one visual zone for a standings table.
type ZoneDef struct {
	Name  string
	From  int
	To    int
	Color string
}

// BrasileiraoSerieAZones are the standard promotion/relegation zones for a
// 20-team Brasileirão Série A season.
var BrasileiraoSerieAZones = []ZoneDef{
	{Name: "Libertadores (Grupos)", From: 1, To: 6, Color: "#00C896"},
	{Name: "Sul-Americana",         From: 7, To: 12, Color: "#FACC15"},
	{Name: "Rebaixamento",          From: 17, To: 20, Color: "#FF4D4D"},
}

// EnsureZones seeds standing_zones for a stage. Idempotent across re-runs:
// inserts each zone only when no row with the same (stage_id, name) exists.
// standing_zones has no unique constraint beyond the PK, so ON CONFLICT DO NOTHING
// would never fire on an auto-UUID — we guard with WHERE NOT EXISTS instead.
// Duplicate rows that may exist from previous failed runs are harmless because
// AggregateStandings uses LATERAL + LIMIT 1 for the zone join.
func (s *Store) EnsureZones(ctx context.Context, stageID string, zones []ZoneDef) error {
	for _, z := range zones {
		_, err := s.db.Exec(ctx, `
			INSERT INTO standing_zones (stage_id, name, rank_from, rank_to, scope, color)
			SELECT $1, $2, $3, $4, 'overall', $5
			WHERE NOT EXISTS (
				SELECT 1 FROM standing_zones
				WHERE stage_id = $1 AND name = $2
			)
		`, stageID, z.Name, z.From, z.To, z.Color)
		if err != nil {
			return fmt.Errorf("ensure zone %q: %w", z.Name, err)
		}
	}
	return nil
}

// AggregateStandings recomputes and upserts standings for every team in a stage
// from stored match results. Zones are assigned automatically if standing_zones
// exist for this stage. Returns the number of team rows written.
func (s *Store) AggregateStandings(ctx context.Context, stageID string) (int, error) {
	tag, err := s.db.Exec(ctx, `
		INSERT INTO standings
			(stage_id, team_id, rank_overall,
			 played, wins, draws, losses,
			 goals_for, goals_against,
			 points, form, zone_id, updated_at)
		WITH home_agg AS (
			SELECT
				home_team_id AS team_id,
				COUNT(*)                                                                   AS played,
				COUNT(*) FILTER (WHERE (score->>'home')::int > (score->>'away')::int)     AS wins,
				COUNT(*) FILTER (WHERE (score->>'home')::int = (score->>'away')::int)     AS draws,
				COUNT(*) FILTER (WHERE (score->>'home')::int < (score->>'away')::int)     AS losses,
				COALESCE(SUM((score->>'home')::int), 0)                                   AS gf,
				COALESCE(SUM((score->>'away')::int), 0)                                   AS gc
			FROM matches
			WHERE stage_id = $1 AND status = 'finished'
			  AND score ? 'home' AND score ? 'away'
			GROUP BY home_team_id
		),
		away_agg AS (
			SELECT
				away_team_id AS team_id,
				COUNT(*)                                                                   AS played,
				COUNT(*) FILTER (WHERE (score->>'away')::int > (score->>'home')::int)     AS wins,
				COUNT(*) FILTER (WHERE (score->>'away')::int = (score->>'home')::int)     AS draws,
				COUNT(*) FILTER (WHERE (score->>'away')::int < (score->>'home')::int)     AS losses,
				COALESCE(SUM((score->>'away')::int), 0)                                   AS gf,
				COALESCE(SUM((score->>'home')::int), 0)                                   AS gc
			FROM matches
			WHERE stage_id = $1 AND status = 'finished'
			  AND score ? 'home' AND score ? 'away'
			GROUP BY away_team_id
		),
		combined AS (
			SELECT team_id,
				SUM(played)::int   AS played,
				SUM(wins)::int     AS wins,
				SUM(draws)::int    AS draws,
				SUM(losses)::int   AS losses,
				SUM(gf)::int       AS goals_for,
				SUM(gc)::int       AS goals_against,
				(SUM(wins)*3 + SUM(draws))::int AS points
			FROM (SELECT * FROM home_agg UNION ALL SELECT * FROM away_agg) t
			GROUP BY team_id
		),
		ranked AS (
			SELECT *,
				ROW_NUMBER() OVER (
					ORDER BY points DESC,
					         (goals_for - goals_against) DESC,
					         goals_for DESC,
					         wins DESC,
					         team_id   -- deterministic tiebreaker
				)::int AS rank_overall
			FROM combined
		),
		form_cte AS (
			SELECT team_id,
				array_agg(result ORDER BY scheduled_at ASC) AS form
			FROM (
				SELECT home_team_id AS team_id, scheduled_at,
					CASE
						WHEN (score->>'home')::int > (score->>'away')::int THEN 'W'
						WHEN (score->>'home')::int = (score->>'away')::int THEN 'D'
						ELSE 'L'
					END AS result
				FROM matches
				WHERE stage_id = $1 AND status = 'finished'
				  AND score ? 'home' AND score ? 'away'
				UNION ALL
				SELECT away_team_id, scheduled_at,
					CASE
						WHEN (score->>'away')::int > (score->>'home')::int THEN 'W'
						WHEN (score->>'away')::int = (score->>'home')::int THEN 'D'
						ELSE 'L'
					END
				FROM matches
				WHERE stage_id = $1 AND status = 'finished'
				  AND score ? 'home' AND score ? 'away'
			) m
			GROUP BY team_id
		)
		SELECT
			$1::uuid,
			r.team_id::uuid,
			r.rank_overall,
			r.played, r.wins, r.draws, r.losses,
			r.goals_for, r.goals_against,
			r.points,
			f.form,
			sz.id AS zone_id,
			now()
		FROM ranked r
		LEFT JOIN form_cte f ON f.team_id = r.team_id
		LEFT JOIN LATERAL (
			SELECT id
			FROM standing_zones
			WHERE stage_id = $1
			  AND scope = 'overall'
			  AND r.rank_overall BETWEEN rank_from AND rank_to
			LIMIT 1
		) sz ON true
		ON CONFLICT (stage_id, team_id) DO UPDATE SET
			rank_overall  = EXCLUDED.rank_overall,
			played        = EXCLUDED.played,
			wins          = EXCLUDED.wins,
			draws         = EXCLUDED.draws,
			losses        = EXCLUDED.losses,
			goals_for     = EXCLUDED.goals_for,
			goals_against = EXCLUDED.goals_against,
			points        = EXCLUDED.points,
			form          = EXCLUDED.form,
			zone_id       = EXCLUDED.zone_id,
			updated_at    = now()
	`, stageID)
	if err != nil {
		return 0, fmt.Errorf("aggregate standings: %w", err)
	}
	return int(tag.RowsAffected()), nil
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
