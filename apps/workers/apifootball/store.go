package apifootball

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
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
//
// skip_rounds from LeagueConfig.SkipRoundPrefixes is persisted into
// structure_config so the API can filter qualifying rounds from the bracket
// view without hardcoding per-competition logic in SQL.
func (s *Store) EnsureLeagueSeason(ctx context.Context, league LeagueConfig, season int) (stageID string, err error) {
	// Deterministic competition ID: namespace hash of slug+season
	compNS := uuid.MustParse("b0000000-1234-5678-abcd-000000000000")
	compID := uuid.NewSHA1(compNS, []byte(fmt.Sprintf("%s:%d", league.Slug, season))).String()

	var cc any = nil
	if league.CountryCode != nil {
		cc = *league.CountryCode
	}

	// Build structure_config: merge skip_rounds (if any) with any existing JSON.
	// Using || so existing keys (e.g. matches_expected for Copa do Mundo) are preserved.
	skipJSON := "[]"
	if len(league.SkipRoundPrefixes) > 0 {
		b, _ := json.Marshal(league.SkipRoundPrefixes)
		skipJSON = string(b)
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO competitions
			(id, sport_id, name, slug, season, tier, country_code, structure_config)
		VALUES ($1, $2, $3, $4, $5, $6, $7, jsonb_build_object('skip_rounds', $8::jsonb))
		ON CONFLICT (slug, season) DO UPDATE SET
			structure_config = competitions.structure_config || jsonb_build_object('skip_rounds', $8::jsonb)
	`, compID, footballSportID, league.Name, league.Slug, season, league.Tier, cc, skipJSON)
	if err != nil {
		return "", fmt.Errorf("upsert competition: %w", err)
	}

	// Re-fetch id in case it already existed with a different UUID
	err = s.db.QueryRow(ctx,
		`SELECT id FROM competitions WHERE slug = $1 AND season = $2`,
		league.Slug, season,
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
	`, stageID, compID, fmt.Sprintf("%s %d", league.Name, season))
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

	// slog.Warn("team not found in DB",
	// 	"api_name", name, "api_id", apiTeamID,
	// 	"candidates", strings.Join(candidates, ", "))
	return "", nil
}

// EnsureTeam inserts a team fetched from api-football and returns its UUID.
// Uses a deterministic UUID based on the api-football team ID so re-runs are idempotent.
func (s *Store) EnsureTeam(ctx context.Context, apiTeamID int, name, country, logoURL string) (string, error) {
	teamID := uuid.NewSHA1(teamNS, []byte(fmt.Sprintf("apifootball:team:%d", apiTeamID))).String()
	externalIDs, _ := json.Marshal(map[string]any{"apifootball": apiTeamID})
	colors := `{"primary":"#6B7280","secondary":"#E8EAF0"}`

	abbr := nationalTeamCode(name)
	if abbr == "" {
		abbr = abbreviate(name)
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO teams (id, sport_id, name, abbr, colors, crest_url, external_ids)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			external_ids = EXCLUDED.external_ids,
			crest_url    = EXCLUDED.crest_url,
			abbr         = CASE
				WHEN TRIM(teams.abbr) = '' OR teams.abbr IS NULL THEN EXCLUDED.abbr
				ELSE teams.abbr
			END
	`, teamID, footballSportID, name, abbr, colors, logoURL, string(externalIDs))
	if err != nil {
		return "", fmt.Errorf("ensure team %q: %w", name, err)
	}
	slog.Info("team created from api-football", "name", name, "api_id", apiTeamID, "id", teamID)
	return teamID, nil
}

// UpdateCrestIfEmpty sets crest_url when the team has none and logoURL is non-empty.
func (s *Store) UpdateCrestIfEmpty(ctx context.Context, teamID, logoURL string) error {
	if logoURL == "" {
		return nil
	}
	_, err := s.db.Exec(ctx, `
		UPDATE teams SET crest_url = $2
		WHERE id = $1 AND (crest_url IS NULL OR crest_url = '')
	`, teamID, logoURL)
	return err
}

// abbreviate returns exactly a 3-char uppercase abbreviation from a team name.
// Single-word → first 3 letters ("Mexico" → "MEX", "Brazil" → "BRA").
// Multi-word  → initials up to 3; if still short, fills from the last word.
// Examples: "South Africa" → "SAF", "Cape Verde Islands" → "CVI".
func abbreviate(name string) string {
	skip := map[string]bool{
		"de": true, "do": true, "da": true, "di": true,
		"the": true, "of": true, "e": true, "&": true, "y": true,
	}
	var words []string
	for _, w := range strings.Fields(name) {
		if !skip[strings.ToLower(w)] && len(w) > 0 {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		words = strings.Fields(name) // fallback: no filtering
	}
	if len(words) == 0 {
		return "???"
	}

	// Build initials string
	abbr := ""
	for _, w := range words {
		r := []rune(w)
		abbr += strings.ToUpper(string(r[0]))
		if len([]rune(abbr)) >= 3 {
			break
		}
	}

	// If fewer than 3 initials, extend by taking more chars from the last meaningful word
	if len([]rune(abbr)) < 3 {
		lastWord := []rune(words[len(words)-1])
		for i := 1; i < len(lastWord) && len([]rune(abbr)) < 3; i++ {
			abbr += strings.ToUpper(string(lastWord[i]))
		}
	}

	// Ensure exactly 3 chars
	r := []rune(abbr)
	if len(r) > 3 {
		r = r[:3]
	}
	return string(r)
}

// nationalTeamCode returns the IOC/FIFA 3-letter code for a national team name,
// or "" if the name is not a recognised national team.
func nationalTeamCode(name string) string {
	codes := map[string]string{
		// Americas
		"Argentina": "ARG", "Bolivia": "BOL", "Brazil": "BRA", "Chile": "CHI",
		"Colombia": "COL", "Ecuador": "ECU", "Paraguay": "PAR", "Peru": "PER",
		"Uruguay": "URU", "Venezuela": "VEN", "Canada": "CAN", "Mexico": "MEX",
		"USA": "USA", "Costa Rica": "CRC", "El Salvador": "SLV", "Guatemala": "GUA",
		"Haiti": "HAI", "Honduras": "HON", "Jamaica": "JAM", "Nicaragua": "NCA",
		"Panama": "PAN", "Trinidad and Tobago": "TRI", "Cuba": "CUB",
		"Curaçao": "CUW",
		// Europe
		"Albania": "ALB", "Andorra": "AND", "Armenia": "ARM", "Austria": "AUT",
		"Azerbaijan": "AZE", "Belarus": "BLR", "Belgium": "BEL",
		"Bosnia & Herzegovina": "BIH", "Bulgaria": "BUL", "Croatia": "CRO",
		"Cyprus": "CYP", "Czech Republic": "CZE", "Denmark": "DEN",
		"England": "ENG", "Estonia": "EST", "Faroe Islands": "FRO",
		"Finland": "FIN", "France": "FRA", "Georgia": "GEO", "Germany": "GER",
		"Gibraltar": "GIB", "Greece": "GRE", "Hungary": "HUN", "Iceland": "ISL",
		"Ireland": "IRL", "Israel": "ISR", "Italy": "ITA", "Kazakhstan": "KAZ",
		"Kosovo": "KVX", "Latvia": "LAT", "Liechtenstein": "LIE",
		"Lithuania": "LTU", "Luxembourg": "LUX", "Malta": "MLT", "Moldova": "MDA",
		"Montenegro": "MNE", "Netherlands": "NED", "North Macedonia": "MKD",
		"Northern Ireland": "NIR", "Norway": "NOR", "Poland": "POL",
		"Portugal": "POR", "Romania": "ROU", "Russia": "RUS", "San Marino": "SMR",
		"Scotland": "SCO", "Serbia": "SRB", "Slovakia": "SVK", "Slovenia": "SVN",
		"Spain": "ESP", "Sweden": "SWE", "Switzerland": "SUI", "Tajikistan": "TJK",
		"Turkey": "TUR", "Türkiye": "TUR", "Ukraine": "UKR", "Wales": "WAL",
		// Africa
		"Algeria": "ALG", "Angola": "ANG", "Benin": "BEN", "Botswana": "BOT",
		"Burkina Faso": "BFA", "Cameroon": "CMR", "Cape Verde": "CPV",
		"Cape Verde Islands": "CPV", "Congo DR": "COD", "Congo": "CGO",
		"Egypt": "EGY", "Equatorial Guinea": "EQG", "Ethiopia": "ETH",
		"Gabon": "GAB", "Gambia": "GAM", "Ghana": "GHA", "Ivory Coast": "CIV",
		"Jordan": "JOR", "Kenya": "KEN", "Mali": "MLI", "Morocco": "MAR",
		"Mozambique": "MOZ", "Namibia": "NAM", "Nigeria": "NGA", "Rwanda": "RWA",
		"Senegal": "SEN", "South Africa": "RSA", "Sudan": "SDN", "Tanzania": "TAN",
		"Togo": "TOG", "Tunisia": "TUN", "Uganda": "UGA", "Zambia": "ZAM",
		"Zimbabwe": "ZIM",
		// Asia
		"Australia": "AUS", "Bahrain": "BHR", "China PR": "CHN", "India": "IND",
		"Indonesia": "IDN", "Iran": "IRN", "Iraq": "IRQ", "Japan": "JPN",
		"Korea DPR": "PRK", "Korea Republic": "KOR", "South Korea": "KOR",
		"Kuwait": "KUW", "Lebanon": "LBN", "Malaysia": "MAS",
		"New Zealand": "NZL", "Oman": "OMA", "Palestine": "PLE",
		"Philippines": "PHI", "Qatar": "QAT", "Saudi Arabia": "KSA",
		"Singapore": "SIN", "Syria": "SYR", "Thailand": "THA",
		"United Arab Emirates": "UAE", "Uzbekistan": "UZB", "Vietnam": "VIE",
	}
	return codes[name]
}

// canonicals maps every known abbreviation / alternate spelling to a single
// shared key so that our DB name and the api-football name resolve to the same
// value even when they differ ("Atlético-MG" ↔ "Atletico Mineiro").
var canonicals = map[string]string{
	// Atlético Mineiro
	"atletico-mg": "atletico mineiro",
	"atletico mg": "atletico mineiro",
	// Athletico Paranaense — DB uses "Athletico-PR"; api-football may use either spelling
	"athletico-pr":        "athletico paranaense",
	"athletico pr":        "athletico paranaense",
	"atletico paranaense": "athletico paranaense",
	"atletico-pr":         "athletico paranaense",
	// Atlético Goianiense
	"atletico-go": "atletico goianiense",
	"atletico go": "atletico goianiense",
	// Red Bull Bragantino
	"red bull bragantino": "bragantino",
	"rb bragantino":       "bragantino",
	// Vasco da Gama
	"vasco da gama": "vasco",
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
	Round       string // api-football "round" field, e.g. "Group Stage - A"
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
			 score, clock, stats, external_id, round)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (id) DO UPDATE SET
			status       = EXCLUDED.status,
			score        = EXCLUDED.score,
			clock        = EXCLUDED.clock,
			round        = EXCLUDED.round,
			stats        = CASE
				WHEN EXCLUDED.stats::text <> '{}'
				THEN EXCLUDED.stats
				ELSE matches.stats
			END
	`,
		m.ID, m.SportID, m.CompID, m.StageID,
		m.HomeTeamID, m.AwayTeamID, m.ScheduledAt, m.Status,
		scoreJSON, clockJSON, statsJSON, m.ExternalID, m.Round,
	)
	return err
}

// StageAndCompForFixture returns the stage_id and competition_id for a match
// already in the DB given its api-football fixture ID.
// Returns ("", "", nil) when the match is not yet imported.
func (s *Store) StageAndCompForFixture(ctx context.Context, fixtureID int) (stageID, compID string, err error) {
	extID := fmt.Sprintf("apifootball:%d", fixtureID)
	qerr := s.db.QueryRow(ctx,
		`SELECT stage_id, competition_id FROM matches WHERE external_id = $1`, extID,
	).Scan(&stageID, &compID)
	if qerr != nil {
		return "", "", nil // not found → caller skips
	}
	return stageID, compID, nil
}

// ─── Event storage ─────────────────────────────────────────────────────────────

// EventRow is one event to persist into match_events.
type EventRow struct {
	MatchID   string
	AthleteID *string // nil when no player ID available
	TeamID    string
	Type      string // our mapped type (goal, yellow, red, sub…)
	Elapsed   int
	Extra     *int
	Payload   map[string]any // player_name, assist_name, assist_id, detail…
}

// MatchWork holds the minimal data a worker needs to fetch events for one match.
type MatchWork struct {
	MatchID   string
	FixtureID int // api-football fixture ID
	HomeTeam  string
	AwayTeam  string
	Label     string // "Home vs Away (YYYY-MM-DD)" — for progress display only
}

// UnprocessedEventMatches returns all finished matches across every stage that
// still need event data (events_fetched = false). Results are ordered newest
// first so the most relevant matches are filled when quota runs out mid-run.
func (s *Store) UnprocessedEventMatches(ctx context.Context) ([]MatchWork, error) {
	rows, err := s.db.Query(ctx, `
		SELECT m.id, m.external_id, m.home_team_id, m.away_team_id,
		       ht.name, at.name,
		       to_char(m.scheduled_at AT TIME ZONE 'UTC', 'YYYY-MM-DD')
		FROM matches m
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.status = 'finished'
		  AND m.events_fetched = false
		  AND m.external_id LIKE 'apifootball:%'
		ORDER BY m.scheduled_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MatchWork
	for rows.Next() {
		var w MatchWork
		var extID, homeName, awayName, date string
		if err := rows.Scan(&w.MatchID, &extID, &w.HomeTeam, &w.AwayTeam, &homeName, &awayName, &date); err != nil {
			return nil, err
		}
		parts := strings.SplitN(extID, ":", 2)
		if len(parts) != 2 {
			continue
		}
		fid, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}
		w.FixtureID = fid
		w.Label = homeName + " vs " + awayName + " (" + date + ")"
		out = append(out, w)
	}
	return out, rows.Err()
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

// ZoneDef describes one visual zone used for group-stage standings (scope='group').
// Regular-league zones are seeded via TransitionDef instead.
type ZoneDef struct {
	Name  string
	From  int
	To    int
	Color string
}

// TransitionDef describes one qualification or relegation path out of a stage.
// EnsureTransitions seeds both a stage_transitions row (with to_stage_id = NULL
// when the destination hasn't been imported yet) and a linked standing_zones row,
// so every zone on a standings table points to a real transition record.
type TransitionDef struct {
	RankFrom int
	RankTo   int
	Name     string // outcome label shown in UI: "Libertadores (Grupos)", "Rebaixamento"
	Color    string // hex from Scout palette
	SlotType string // "direct" | "play_in" | "wild_card" | "qualifying"
}

// transitionNS is the UUID v5 namespace for deterministic stage_transitions IDs.
var transitionNS = uuid.MustParse("e2000000-5678-5000-8000-000000000001")

// EnsureTransitions seeds stage_transitions + standing_zones from a list of
// TransitionDefs. Idempotent — safe to re-run at any point. Uses deterministic
// UUIDs so repeated calls produce identical rows.
func (s *Store) EnsureTransitions(ctx context.Context, stageID string, transitions []TransitionDef) error {
	for _, t := range transitions {
		tID := uuid.NewSHA1(transitionNS,
			[]byte(fmt.Sprintf("%s:%s", stageID, t.Name))).String()

		_, err := s.db.Exec(ctx, `
			INSERT INTO stage_transitions
				(id, from_stage_id, to_stage_id,
				 selector_type, selector_config,
				 slot_type, outcome_label)
			VALUES ($1, $2, NULL,
			        'rank_range', $3::jsonb,
			        $4, $5)
			ON CONFLICT (id) DO UPDATE SET
				selector_config = EXCLUDED.selector_config,
				slot_type       = EXCLUDED.slot_type,
				outcome_label   = EXCLUDED.outcome_label
		`, tID, stageID,
			fmt.Sprintf(`{"from":%d,"to":%d}`, t.RankFrom, t.RankTo),
			t.SlotType, t.Name)
		if err != nil {
			return fmt.Errorf("ensure transition %q: %w", t.Name, err)
		}

		_, err = s.db.Exec(ctx, `
			INSERT INTO standing_zones
				(stage_id, name, rank_from, rank_to, scope, color, transition_id)
			SELECT $1, $2, $3, $4, 'overall', $5, $6
			WHERE NOT EXISTS (
				SELECT 1 FROM standing_zones WHERE stage_id = $1 AND name = $2
			)
		`, stageID, t.Name, t.RankFrom, t.RankTo, t.Color, tID)
		if err != nil {
			return fmt.Errorf("ensure zone %q: %w", t.Name, err)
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
			 points, form, zone_id, extra_stats, updated_at)
		WITH all_teams AS (
			-- Seed the team list from ALL matches (any status) so that standings
			-- rows exist even before any match is finished (pre-season / round 1).
			SELECT DISTINCT home_team_id AS team_id FROM matches
			WHERE stage_id = $1
			  AND (round IS NULL OR round LIKE 'Regular Season%')
			UNION
			SELECT DISTINCT away_team_id FROM matches
			WHERE stage_id = $1
			  AND (round IS NULL OR round LIKE 'Regular Season%'
			)),
		home_agg AS (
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
			  AND (round IS NULL OR round LIKE 'Regular Season%')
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
			  AND (round IS NULL OR round LIKE 'Regular Season%')
			GROUP BY away_team_id
		),
		combined AS (
			SELECT
				t.team_id,
				COALESCE(SUM(a.played),0)::int   AS played,
				COALESCE(SUM(a.wins),0)::int     AS wins,
				COALESCE(SUM(a.draws),0)::int    AS draws,
				COALESCE(SUM(a.losses),0)::int   AS losses,
				COALESCE(SUM(a.gf),0)::int       AS goals_for,
				COALESCE(SUM(a.gc),0)::int       AS goals_against,
				(COALESCE(SUM(a.wins),0)*3 + COALESCE(SUM(a.draws),0))::int AS raw_points
			FROM all_teams t
			LEFT JOIN (SELECT * FROM home_agg UNION ALL SELECT * FROM away_agg) a
				ON a.team_id = t.team_id
			GROUP BY t.team_id
		),
		adjusted AS (
			-- Apply any manual point deductions/bonuses from standing_adjustments.
			-- extra_stats carries audit data so the UI can show the adjustment note.
			SELECT c.*,
				c.raw_points + COALESCE(adj.delta, 0)          AS points,
				COALESCE(adj.delta, 0)                          AS points_adjustment,
				COALESCE(adj.reasons, ARRAY[]::text[])          AS adjustment_reasons
			FROM combined c
			LEFT JOIN (
				SELECT team_id,
					SUM(points_delta)::int        AS delta,
					array_agg(reason ORDER BY created_at) AS reasons
				FROM standing_adjustments
				WHERE stage_id = $1
				GROUP BY team_id
			) adj ON adj.team_id = c.team_id
		),
		ranked AS (
			SELECT *,
				ROW_NUMBER() OVER (
					-- Brasileirão tiebreaker order: pts → wins → GD → GP → deterministic
					ORDER BY points DESC,
					         wins DESC,
					         (goals_for - goals_against) DESC,
					         goals_for DESC,
					         team_id
				)::int AS rank_overall
			FROM adjusted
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
				  AND (round IS NULL OR round LIKE 'Regular Season%')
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
				  AND (round IS NULL OR round LIKE 'Regular Season%')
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
			CASE
				WHEN r.points_adjustment <> 0
				THEN jsonb_build_object(
					'points_raw',        r.raw_points,
					'points_adjustment', r.points_adjustment,
					'adjustment_reasons', to_jsonb(r.adjustment_reasons)
				)
				ELSE '{}'::jsonb
			END AS extra_stats,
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
			extra_stats   = EXCLUDED.extra_stats,
			updated_at    = now()
	`, stageID)
	if err != nil {
		return 0, fmt.Errorf("aggregate standings: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

// ─── Group-stage standings (Copa do Mundo / UEFA groups) ──────────────────────

// GroupTeamStanding holds one team row from api-football's standings endpoint.
type GroupTeamStanding struct {
	GroupName    string
	RankInGroup  int
	TeamAPIID    int
	TeamName     string
	Played       int
	Wins         int
	Draws        int
	Losses       int
	GoalsFor     int
	GoalsAgainst int
	Points       int
	Form         []string // ["W","W","D","L","L"]
}

// EnsureGroupZones seeds standing_zones with scope='group' for a stage.
// These zones are matched against rank_in_group, not rank_overall.
func (s *Store) EnsureGroupZones(ctx context.Context, stageID string, zones []ZoneDef) error {
	for _, z := range zones {
		_, err := s.db.Exec(ctx, `
			INSERT INTO standing_zones (stage_id, name, rank_from, rank_to, scope, color)
			SELECT $1, $2, $3, $4, 'group', $5
			WHERE NOT EXISTS (
				SELECT 1 FROM standing_zones
				WHERE stage_id = $1 AND name = $2
			)
		`, stageID, z.Name, z.From, z.To, z.Color)
		if err != nil {
			return fmt.Errorf("ensure group zone %q: %w", z.Name, err)
		}
	}
	return nil
}

// UpsertGroupStandings writes pre-computed group-stage standings fetched from
// api-football into the standings table. Each team gets rank_in_group set and
// zone_id assigned from 'group'-scoped zones. rank_overall is computed as a
// deterministic global sort: alphabetical group × 4 + rank_in_group.
func (s *Store) UpsertGroupStandings(ctx context.Context, stageID string, rows []GroupTeamStanding) (int, error) {
	// Pre-load group zones (scope='group') for this stage.
	type zoneRow struct {
		id   string
		from int
		to   int
	}
	zoneRows, err := s.db.Query(ctx,
		`SELECT id, rank_from, rank_to FROM standing_zones WHERE stage_id = $1 AND scope = 'group'`,
		stageID,
	)
	if err != nil {
		return 0, fmt.Errorf("load group zones: %w", err)
	}
	defer zoneRows.Close()
	zoneMap := map[int]string{} // rank_in_group → zone_id
	for zoneRows.Next() {
		var z zoneRow
		if err := zoneRows.Scan(&z.id, &z.from, &z.to); err != nil {
			return 0, err
		}
		for rank := z.from; rank <= z.to; rank++ {
			zoneMap[rank] = z.id
		}
	}
	if err := zoneRows.Err(); err != nil {
		return 0, err
	}

	// Build a global rank from the group name (alphabetical) and rank_in_group.
	// Groups come as "Group A", "Group B", … — extract the letter for sorting.
	groupIndex := map[string]int{} // groupName → insertion order
	nextIdx := 0
	for _, r := range rows {
		if _, ok := groupIndex[r.GroupName]; !ok {
			groupIndex[r.GroupName] = nextIdx
			nextIdx++
		}
	}

	n := 0
	for _, r := range rows {
		teamID, err := s.ResolveTeam(ctx, r.TeamAPIID, r.TeamName)
		if err != nil {
			return n, fmt.Errorf("resolve team %q: %w", r.TeamName, err)
		}
		if teamID == "" {
			slog.Warn("group standings: team not found, skipping",
				"api_id", r.TeamAPIID, "name", r.TeamName)
			continue
		}

		rankOverall := groupIndex[r.GroupName]*4 + r.RankInGroup

		var zoneIDArg any
		if zid, ok := zoneMap[r.RankInGroup]; ok {
			zoneIDArg = zid
		}

		form := r.Form
		if form == nil {
			form = []string{}
		}

		_, err = s.db.Exec(ctx, `
			INSERT INTO standings
				(stage_id, team_id, rank_overall, rank_in_group, group_name,
				 played, wins, draws, losses,
				 goals_for, goals_against, points, form, zone_id, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,now())
			ON CONFLICT (stage_id, team_id) DO UPDATE SET
				rank_overall  = EXCLUDED.rank_overall,
				rank_in_group = EXCLUDED.rank_in_group,
				group_name    = EXCLUDED.group_name,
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
		`, stageID, teamID, rankOverall, r.RankInGroup, r.GroupName,
			r.Played, r.Wins, r.Draws, r.Losses,
			r.GoalsFor, r.GoalsAgainst, r.Points, form, zoneIDArg,
		)
		if err != nil {
			return n, fmt.Errorf("upsert group standing team %q: %w", r.TeamName, err)
		}
		n++
	}
	return n, nil
}

// UpdateWCRanks sets wc_rank for 3rd-place teams using the pre-computed ranking
// returned by api-football's standings endpoint. It does NOT touch group_name or
// rank_in_group — those come from the group's own upsert.
func (s *Store) UpdateWCRanks(ctx context.Context, stageID string, rows []GroupTeamStanding) error {
	for _, r := range rows {
		teamID, err := s.ResolveTeam(ctx, r.TeamAPIID, r.TeamName)
		if err != nil || teamID == "" {
			continue
		}
		_, err = s.db.Exec(ctx,
			`UPDATE standings SET wc_rank = $3 WHERE stage_id = $1 AND team_id = $2`,
			stageID, teamID, r.RankInGroup,
		)
		if err != nil {
			return fmt.Errorf("update wc_rank team %q: %w", r.TeamName, err)
		}
	}
	return nil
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
