package domain

type Standing struct {
	ID               string         `json:"id"`
	StageID          string         `json:"stage_id"`
	TeamID           string         `json:"team_id"`
	RankOverall      *int           `json:"rank_overall,omitempty"`
	RankInGroup      *int           `json:"rank_in_group,omitempty"`
	GroupName        *string        `json:"group_name,omitempty"`
	Seed             *int           `json:"seed,omitempty"`
	Played           int            `json:"played"`
	Wins             int            `json:"wins"`
	Draws            int            `json:"draws"`
	Losses           int            `json:"losses"`
	GoalsFor         int            `json:"goals_for"`
	GoalsAgainst     int            `json:"goals_against"`
	GoalDiff         int            `json:"goal_diff"`
	Points           int            `json:"points"`
	Form             []string       `json:"form"`
	Clinched         bool           `json:"clinched"`
	ZoneID           *string        `json:"zone_id,omitempty"`
	WCRank           *int           `json:"wc_rank,omitempty"`
	BracketPartition *string        `json:"bracket_partition,omitempty"`
	ExtraStats       map[string]any `json:"extra_stats,omitempty"`
	Team             *Team          `json:"team,omitempty"`
	ZoneColor        *string        `json:"zone_color,omitempty"`
	ZoneName         *string        `json:"zone_name,omitempty"`
}
