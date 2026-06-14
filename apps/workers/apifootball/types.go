package apifootball

// ─── API response envelope ─────────────────────────────────────────────────────

type Response[T any] struct {
	Results  int    `json:"results"`
	Response []T    `json:"response"`
}

// ─── Fixtures ──────────────────────────────────────────────────────────────────

type FixtureItem struct {
	Fixture FixtureInfo `json:"fixture"`
	League  LeagueInfo  `json:"league"`
	Teams   TeamsInfo   `json:"teams"`
	Goals   GoalsInfo   `json:"goals"`
	Score   ScoreDetail `json:"score"`
}

type FixtureInfo struct {
	ID     int          `json:"id"`
	Date   string       `json:"date"`
	Status FixtureStatus `json:"status"`
}

type FixtureStatus struct {
	Short   string `json:"short"`
	Elapsed *int   `json:"elapsed"`
}

type LeagueInfo struct {
	ID     int    `json:"id"`
	Season int    `json:"season"`
	Round  string `json:"round"`
}

type TeamsInfo struct {
	Home TeamRef `json:"home"`
	Away TeamRef `json:"away"`
}

type TeamRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type GoalsInfo struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

type ScoreDetail struct {
	FullTime GoalsInfo `json:"fulltime"`
	HalfTime GoalsInfo `json:"halftime"`
}

// ─── Teams ────────────────────────────────────────────────────────────────────

type TeamItem struct {
	Team  TeamDetail `json:"team"`
	Venue VenueInfo  `json:"venue"`
}

type TeamDetail struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
	Logo    string `json:"logo"`
}

type VenueInfo struct {
	Name string `json:"name"`
	City string `json:"city"`
}

// ─── Match statistics ──────────────────────────────────────────────────────────

type StatisticsItem struct {
	Team       TeamRef    `json:"team"`
	Statistics []StatLine `json:"statistics"`
}

type StatLine struct {
	Type  string `json:"type"`
	Value any    `json:"value"` // int | string ("52%") | null
}

// ─── Events ───────────────────────────────────────────────────────────────────

type EventItem struct {
	Time     EventTime `json:"time"`
	Team     TeamRef   `json:"team"`
	Player   PlayerRef `json:"player"`
	Assist   PlayerRef `json:"assist"`
	Type     string    `json:"type"`   // "Goal", "Card", "subst", "Var"
	Detail   string    `json:"detail"` // "Normal Goal", "Own Goal", "Penalty", "Yellow Card", "Red Card"
	Comments *string   `json:"comments"`
}

type EventTime struct {
	Elapsed int  `json:"elapsed"`
	Extra   *int `json:"extra"`
}

type PlayerRef struct {
	ID   *int   `json:"id"`
	Name string `json:"name"`
}

// ─── Standings ────────────────────────────────────────────────────────────────

// StandingsResponseItem is the top-level item inside the "response" array for
// GET /standings. api-football wraps group arrays in a nested structure.
type StandingsResponseItem struct {
	League struct {
		// Standings is a slice-of-slices: one inner slice per group.
		Standings [][]TeamStandingItem `json:"standings"`
	} `json:"league"`
}

// TeamStandingItem is one team row inside a group standings array.
type TeamStandingItem struct {
	Rank   int     `json:"rank"`
	Team   TeamRef `json:"team"`
	Points int     `json:"points"`
	Group  string  `json:"group"` // "Group A", "Group B", …
	Form   string  `json:"form"`  // e.g. "WWDLL"
	All    struct {
		Played int       `json:"played"`
		Win    int       `json:"win"`
		Draw   int       `json:"draw"`
		Lose   int       `json:"lose"`
		Goals  GoalsInfo `json:"goals"`
	} `json:"all"`
}

// ─── Stat keys ────────────────────────────────────────────────────────────────

// Known stat type keys returned by api-football
const (
	StatShotsOnGoal    = "Shots on Goal"
	StatShotsOffGoal   = "Shots off Goal"
	StatTotalShots     = "Total Shots"
	StatBlockedShots   = "Blocked Shots"
	StatShotsInsideBox = "Shots insidebox"
	StatShotsOutside   = "Shots outsidebox"
	StatFouls          = "Fouls"
	StatCornerKicks    = "Corner Kicks"
	StatOffsides       = "Offsides"
	StatPossession     = "Ball Possession"
	StatYellowCards    = "Yellow Cards"
	StatRedCards       = "Red Cards"
	StatGKSaves        = "Goalkeeper Saves"
	StatTotalPasses    = "Total passes"
	StatAccuratePasses = "Passes accurate"
)
