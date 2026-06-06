package domain

type SeasonCompetition struct {
	CompetitionID   string         `json:"competition_id"`
	CompetitionName string         `json:"competition_name"`
	CompetitionSlug string         `json:"competition_slug"`
	Finish          *string        `json:"finish,omitempty"`
	FinalRank       *int           `json:"final_rank,omitempty"`
	BasicStats      map[string]any `json:"basic_stats"`
}

type TeamSeasonGroup struct {
	Season  int                 `json:"season"`
	Entries []SeasonCompetition `json:"entries"`
}

type TeamHistory struct {
	Team    Team              `json:"team"`
	History []TeamSeasonGroup `json:"history"`
}
