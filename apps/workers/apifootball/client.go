package apifootball

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://v3.football.api-sports.io"

// Client wraps the api-football v3 HTTP API with built-in rate limiting.
// The free tier allows 100 req/day; paid tiers allow up to 7 500 req/day.
// We default to one request every 500 ms (≈ 2 req/s) which is safe for any tier.
type Client struct {
	apiKey     string
	httpClient *http.Client
	minGap     time.Duration
	lastCall   time.Time
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 20 * time.Second},
		minGap:     500 * time.Millisecond,
	}
}

func (c *Client) get(ctx context.Context, path string, params map[string]string) ([]byte, error) {
	elapsed := time.Since(c.lastCall)
	if elapsed < c.minGap {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.minGap - elapsed):
		}
	}
	c.lastCall = time.Now()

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
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api-football: status %d for %s: %s", resp.StatusCode, path, body)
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
