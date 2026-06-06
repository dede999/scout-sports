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

// ─── Match statistics ──────────────────────────────────────────────────────────

type StatisticsItem struct {
	Team       TeamRef    `json:"team"`
	Statistics []StatLine `json:"statistics"`
}

type StatLine struct {
	Type  string `json:"type"`
	Value any    `json:"value"` // int | string ("52%") | null
}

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
