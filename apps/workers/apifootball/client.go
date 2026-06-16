package apifootball

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const baseURL = "https://v3.football.api-sports.io"

// ErrQuotaExceeded is returned when the api-football daily request quota is
// exhausted. Callers should treat this as a terminal condition for the day.
var ErrQuotaExceeded = errors.New("api-football: daily quota exceeded")

// ErrRateLimited is returned on HTTP 429 (per-minute rate limit exceeded).
// Unlike ErrQuotaExceeded this is transient — backing off and retrying after
// ~60s is enough for the window to reset.
var ErrRateLimited = errors.New("api-football: per-minute rate limit exceeded")

// Client wraps the api-football v3 HTTP API with built-in rate limiting.
// All methods are safe for concurrent use.
type Client struct {
	apiKey       string
	httpClient   *http.Client
	mu           sync.Mutex // guards lastCall for concurrent rate limiting
	minGap       time.Duration
	lastCall     time.Time
	requestCount atomic.Int64
}

// RequestCount returns the total number of API requests made by this client.
func (c *Client) RequestCount() int64 {
	return c.requestCount.Load()
}

// NewClient creates a rate-limited api-football client.
// ratePerMin is requests-per-minute (30 for the Pro plan, 10 for Free).
func NewClient(apiKey string, ratePerMin int) *Client {
	if ratePerMin <= 0 {
		ratePerMin = 30
	}
	gap := time.Duration(float64(time.Minute)/float64(ratePerMin)) + 100*time.Millisecond
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 20 * time.Second},
		minGap:     gap,
	}
}

func (c *Client) get(ctx context.Context, path string, params map[string]string) ([]byte, error) {
	// Rate-limit enforcement is serialised so concurrent callers are staggered
	// by minGap rather than racing on lastCall.
	c.mu.Lock()
	elapsed := time.Since(c.lastCall)
	if elapsed < c.minGap {
		wait := c.minGap - elapsed
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
		c.mu.Lock()
	}
	c.lastCall = time.Now()
	c.mu.Unlock()

	c.requestCount.Add(1)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-apisports-key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	q := req.URL.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("api-football GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("api-football read body: %w", err)
	}

	// HTTP 429 = per-minute rate limit hit (transient)
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, ErrRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api-football: status %d for %s: %s", resp.StatusCode, path, body)
	}

	// api-football returns 200 even when the daily quota is exhausted; detect
	// it from the application-level errors object in the response body.
	var envelope struct {
		Errors json.RawMessage `json:"errors"`
	}
	if json.Unmarshal(body, &envelope) == nil {
		// errors field is {} (empty object) when OK; check for "requests" key
		raw := strings.TrimSpace(string(envelope.Errors))
		if raw != "{}" && raw != "[]" && raw != "" &&
			strings.Contains(raw, "requests") {
			return nil, ErrQuotaExceeded
		}
	}

	return body, nil
}

// Fixtures returns all fixtures for a given league + season.
func (c *Client) Fixtures(ctx context.Context, leagueID, season int) ([]FixtureItem, error) {
	body, err := c.get(ctx, "/fixtures", map[string]string{
		"league": strconv.Itoa(leagueID),
		"season": strconv.Itoa(season),
	})
	if err != nil {
		return nil, err
	}
	var resp Response[FixtureItem]
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("api-football parse fixtures: %w", err)
	}
	return resp.Response, nil
}

// LiveFixtures returns all fixtures currently in progress across all leagues.
// Calls /fixtures?live=all — counts as one request against the quota.
func (c *Client) LiveFixtures(ctx context.Context) ([]FixtureItem, error) {
	body, err := c.get(ctx, "/fixtures", map[string]string{"live": "all"})
	if err != nil {
		return nil, err
	}
	var resp Response[FixtureItem]
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("api-football parse live fixtures: %w", err)
	}
	return resp.Response, nil
}

// Statistics returns per-team stats for a single finished fixture.
// Returns nil, nil when stats are not yet available.
func (c *Client) Statistics(ctx context.Context, fixtureID int) ([]StatisticsItem, error) {
	body, err := c.get(ctx, "/fixtures/statistics", map[string]string{
		"fixture": strconv.Itoa(fixtureID),
	})
	if err != nil {
		return nil, err
	}
	var resp Response[StatisticsItem]
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("api-football parse statistics: %w", err)
	}
	return resp.Response, nil
}

// Events returns all events for a single fixture (goals, cards, subs).
// Returns an empty slice when the fixture has no events (0-0, no cards).
func (c *Client) Events(ctx context.Context, fixtureID int) ([]EventItem, error) {
	body, err := c.get(ctx, "/fixtures/events", map[string]string{
		"fixture": strconv.Itoa(fixtureID),
	})
	if err != nil {
		return nil, err
	}
	var resp Response[EventItem]
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("api-football parse events: %w", err)
	}
	return resp.Response, nil
}

// GroupStandings fetches the standings for a group-stage competition from
// api-football and returns a slice-of-slices (one per group). Returns nil
// when the competition has no standings data yet.
func (c *Client) GroupStandings(ctx context.Context, leagueID, season int) ([][]TeamStandingItem, error) {
	body, err := c.get(ctx, "/standings", map[string]string{
		"league": strconv.Itoa(leagueID),
		"season": strconv.Itoa(season),
	})
	if err != nil {
		return nil, err
	}
	var resp Response[StandingsResponseItem]
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("api-football parse standings: %w", err)
	}
	if len(resp.Response) == 0 {
		return nil, nil
	}
	return resp.Response[0].League.Standings, nil
}

// Team fetches metadata for a single team by its api-football ID.
// Returns nil, nil when the team is not found.
func (c *Client) Team(ctx context.Context, teamID int) (*TeamItem, error) {
	body, err := c.get(ctx, "/teams", map[string]string{
		"id": strconv.Itoa(teamID),
	})
	if err != nil {
		return nil, err
	}
	var resp Response[TeamItem]
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("api-football parse team: %w", err)
	}
	if len(resp.Response) == 0 {
		return nil, nil
	}
	return &resp.Response[0], nil
}

// ─── Stat value helpers ────────────────────────────────────────────────────────

// IntStat extracts an integer from a StatLine value (handles nil, int, float64, string).
func IntStat(v any) (int, bool) {
	if v == nil {
		return 0, false
	}
	switch val := v.(type) {
	case float64:
		return int(val), true
	case int:
		return val, true
	case string:
		s := strings.TrimSuffix(val, "%")
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

// MapStats converts a pair of StatisticsItem (home, away) into our stats jsonb structure.
func MapStats(items []StatisticsItem) map[string]any {
	if len(items) < 2 {
		return nil
	}

	idx := func(stats []StatLine, key string) (int, bool) {
		for _, s := range stats {
			if s.Type == key {
				return IntStat(s.Value)
			}
		}
		return 0, false
	}

	home := items[0].Statistics
	away := items[1].Statistics

	out := map[string]any{}

	set := func(key, apiKey string) {
		h, hok := idx(home, apiKey)
		a, aok := idx(away, apiKey)
		if hok || aok {
			out[key] = map[string]int{"home": h, "away": a}
		}
	}

	set("possession",      StatPossession)
	set("shots",           StatTotalShots)
	set("shots_on_target", StatShotsOnGoal)
	set("corners",         StatCornerKicks)
	set("fouls",           StatFouls)
	set("yellow_cards",    StatYellowCards)
	set("red_cards",       StatRedCards)
	set("offsides",        StatOffsides)
	set("saves",           StatGKSaves)

	return out
}
