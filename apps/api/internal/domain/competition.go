package domain

// CompetitionSeason is returned by GET /v1/competitions/:slug/season/:season.
// It contains the competition metadata, the resolved stage UUID, and the full
// list of seasons available for that competition (for building a season picker).
type CompetitionSeason struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Slug             string  `json:"slug"`
	CountryCode      *string `json:"country_code,omitempty"`
	Tier             int     `json:"tier"`
	StageID          string  `json:"stage_id"`
	Season           int     `json:"season"`
	Seasons          []int   `json:"seasons"`
	MatchesWithScore  int `json:"matches_with_score"`  // finished matches that count toward standings
	MatchesWithEvents int `json:"matches_with_events"` // matches where events (goals/cards) were fetched
	MatchesExpected   int `json:"matches_expected"`    // expected for a full round-robin (0 = unknown)
}

// TopScorer is one row in the artilheiros ranking.
type TopScorer struct {
	AthleteID    string      `json:"athlete_id"`
	AthleteName  string      `json:"athlete_name"`
	TeamID       *string     `json:"team_id,omitempty"`
	TeamName     *string     `json:"team_name,omitempty"`
	TeamColors   *TeamColors `json:"team_colors,omitempty"`
	Goals        int         `json:"goals"`
	Assists      int         `json:"assists"`
	OwnGoals     int         `json:"own_goals"`
	PenaltyGoals int         `json:"penalty_goals"`
}

// TopCard is one row in the disciplinary ranking.
type TopCard struct {
	AthleteID   string      `json:"athlete_id"`
	AthleteName string      `json:"athlete_name"`
	TeamID      *string     `json:"team_id,omitempty"`
	TeamName    *string     `json:"team_name,omitempty"`
	TeamColors  *TeamColors `json:"team_colors,omitempty"`
	YellowCards int         `json:"yellow_cards"`
	RedCards    int         `json:"red_cards"`
}
