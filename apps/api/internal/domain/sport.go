package domain

import "time"

type Sport struct {
	ID     string         `json:"id"`
	Slug   string         `json:"slug"`
	Name   string         `json:"name"`
	Config map[string]any `json:"config"`
}

type TeamColors struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
}

type Team struct {
	ID          string         `json:"id"`
	SportID     string         `json:"sport_id"`
	Name        string         `json:"name"`
	Abbr        string         `json:"abbr"`
	Colors      TeamColors     `json:"colors"`
	CrestURL    string         `json:"crest_url"`
	FoundedYear *int           `json:"founded_year,omitempty"`
	Arena       string         `json:"arena,omitempty"`
	ExternalIDs map[string]any `json:"external_ids,omitempty"`
}

type Athlete struct {
	ID            string         `json:"id"`
	SportID       string         `json:"sport_id"`
	CurrentTeamID *string        `json:"current_team_id,omitempty"`
	Name          string         `json:"name"`
	Position      string         `json:"position"`
	PhotoURL      string         `json:"photo_url,omitempty"`
	ExternalIDs   map[string]any `json:"external_ids,omitempty"`
}

type MatchStatus string

const (
	MatchStatusScheduled MatchStatus = "scheduled"
	MatchStatusLive      MatchStatus = "live"
	MatchStatusHalftime  MatchStatus = "halftime"
	MatchStatusFinished  MatchStatus = "finished"
	MatchStatusPostponed MatchStatus = "postponed"
	MatchStatusCancelled MatchStatus = "cancelled"
)

type MatchEventType string

const (
	// Futebol
	EventGoal      MatchEventType = "goal"
	EventOwnGoal   MatchEventType = "own_goal"
	EventYellow    MatchEventType = "yellow"
	EventRed       MatchEventType = "red"
	EventSub       MatchEventType = "sub"
	EventPenalty   MatchEventType = "penalty_goal"
	EventFullTime  MatchEventType = "full_time"
	EventHalfTime  MatchEventType = "half_time"
	// Baseball
	EventHomeRun   MatchEventType = "homerun"
	EventGrandSlam MatchEventType = "grand_slam"
	EventRunScored MatchEventType = "run_scored"
	EventStrikeout MatchEventType = "strikeout"
	EventInningEnd MatchEventType = "inning_end"
	// Hockey
	EventHatTrick    MatchEventType = "hat_trick"
	EventPenaltyShot MatchEventType = "penalty_shot_goal"
	EventPeriodEnd   MatchEventType = "period_end"
	// Cricket
	EventSix    MatchEventType = "six"
	EventFour   MatchEventType = "four"
	EventWicket MatchEventType = "wicket"
	EventRun    MatchEventType = "run"
)

type CompetitionMeta struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Slug         string  `json:"slug"`
	CountryCode  *string `json:"country_code,omitempty"`
	Tier         int     `json:"tier"`
	LatestSeason *int    `json:"latest_season,omitempty"`
}

type Match struct {
	ID            string           `json:"id"`
	SportID       string           `json:"sport_id"`
	CompetitionID string           `json:"competition_id"`
	StageID       string           `json:"stage_id"`
	HomeTeamID    string           `json:"home_team_id"`
	AwayTeamID    string           `json:"away_team_id"`
	ScheduledAt   time.Time        `json:"scheduled_at"`
	Status        MatchStatus      `json:"status"`
	Score         map[string]any   `json:"score"`
	Clock         map[string]any   `json:"clock"`
	Stats         map[string]any   `json:"stats,omitempty"`
	ExternalID    string           `json:"external_id,omitempty"`
	SeriesID      *string          `json:"series_id,omitempty"`
	Round         *string          `json:"round,omitempty"`
	HomeTeam      *Team            `json:"home_team,omitempty"`
	AwayTeam      *Team            `json:"away_team,omitempty"`
	Events        []MatchEvent     `json:"events,omitempty"`
	Competition   *CompetitionMeta `json:"competition,omitempty"`
}

// KnockoutRound groups matches from the same round label into series pairs.
// For 2-leg knockout rounds, each series has two legs (leg_index 0 and 1).
type KnockoutSeries struct {
	HomeTeamID string  `json:"home_team_id"`
	AwayTeamID string  `json:"away_team_id"`
	HomeTeam   *Team   `json:"home_team,omitempty"`
	AwayTeam   *Team   `json:"away_team,omitempty"`
	Legs       []Match `json:"legs"`
}

type KnockoutRound struct {
	Label  string           `json:"label"`
	Order  int              `json:"order"`
	Series []KnockoutSeries `json:"series"`
}

type MatchEvent struct {
	ID            string         `json:"id"`
	MatchID       string         `json:"match_id"`
	AthleteID     *string        `json:"athlete_id,omitempty"`
	TeamID        string         `json:"team_id"`
	Type          MatchEventType `json:"type"`
	ClockSnapshot map[string]any `json:"clock_snapshot"`
	Payload       map[string]any `json:"payload,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	Team          *Team          `json:"team,omitempty"`
	Athlete       *Athlete       `json:"athlete,omitempty"`
}
