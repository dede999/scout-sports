package store

// matchCols and matchJoins are building blocks for dynamic queries in MatchStore.
// List appends a WHERE clause at runtime (filter values go via args — never interpolated).
// GetByID uses them with a fixed WHERE m.id = $1.
const matchCols = `
	m.id, m.sport_id, m.competition_id, m.stage_id,
	m.home_team_id, m.away_team_id, m.scheduled_at, m.status,
	m.score, m.clock, m.stats, m.external_id, m.series_id, m.round,
	ht.id, ht.name, ht.abbr, ht.colors, ht.crest_url,
	at.id, at.name, at.abbr, at.colors, at.crest_url,
	c.id, c.name, c.slug, c.country_code, c.tier`

const matchJoins = `
	FROM matches m
	JOIN teams ht ON ht.id = m.home_team_id
	JOIN teams at ON at.id = m.away_team_id
	LEFT JOIN competitions c ON c.id = m.competition_id`

const sqlMatchEvents = `
	SELECT id, match_id, athlete_id, team_id, type,
	       clock_snapshot, payload, created_at
	FROM match_events
	WHERE match_id = $1
	ORDER BY created_at ASC
`
