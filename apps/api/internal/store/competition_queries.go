package store

const sqlCompetitionSeasonInfo = `
	SELECT c.id, c.name, c.slug, c.country_code, c.tier, cs.id,
	       COUNT(m.id) FILTER (
	           WHERE m.status = 'finished'
	             AND m.score ? 'home' AND m.score ? 'away'
	       )::int AS matches_with_score,
	       COUNT(m.id) FILTER (
	           WHERE m.events_fetched = true
	       )::int AS matches_with_events,
	       COALESCE(
	           NULLIF((c.structure_config->>'matches_expected')::int, 0),
	           (SELECT (COUNT(DISTINCT t.id) * (COUNT(DISTINCT t.id) - 1))::int
	            FROM (
	                SELECT home_team_id AS id FROM matches WHERE stage_id = cs.id
	                UNION
	                SELECT away_team_id FROM matches WHERE stage_id = cs.id
	            ) t)
	       )::int AS matches_expected
	FROM competitions c
	JOIN competition_stages cs ON cs.competition_id = c.id AND cs.slug = 'main'
	LEFT JOIN matches m ON m.stage_id = cs.id
	WHERE c.slug = $1 AND c.season = $2
	GROUP BY c.id, c.name, c.slug, c.country_code, c.tier, cs.id
`

const sqlCompetitionSeasons = `
	SELECT c2.season
	FROM competitions c2
	WHERE c2.slug = $1
	ORDER BY c2.season DESC
`

const sqlCompetitionListAll = `
	SELECT MIN(c.id::text)::uuid AS id, MIN(c.name) AS name, c.slug,
	       MIN(c.country_code) AS country_code, MIN(c.tier) AS tier,
	       MAX(c.season) AS latest_season
	FROM competitions c
	GROUP BY c.slug
	ORDER BY MIN(c.tier), MIN(c.name)
`

// sqlCompetitionRounds fetches knockout matches for a competition+season.
// Rounds matching prefixes in structure_config->'skip_rounds' are excluded.
// Parameters: $1 = slug, $2 = season (used twice — once for the main join,
// once for the skip_rounds subquery).
const sqlCompetitionRounds = `
	SELECT
		m.id, m.home_team_id, m.away_team_id, m.scheduled_at, m.status,
		m.score, m.round,
		ht.id, ht.name, ht.abbr, ht.colors, ht.crest_url,
		at.id, at.name, at.abbr, at.colors, at.crest_url
	FROM matches m
	JOIN competition_stages cs ON cs.id = m.stage_id AND cs.slug = 'main'
	JOIN competitions c ON c.id = cs.competition_id AND c.slug = $1 AND c.season = $2
	LEFT JOIN teams ht ON ht.id = m.home_team_id
	LEFT JOIN teams at ON at.id = m.away_team_id
	WHERE m.round IS NOT NULL
	  AND m.round NOT LIKE 'Regular Season%'
	  AND m.round NOT LIKE 'Group Stage%'
	  AND m.round NOT LIKE 'League Stage%'
	  AND m.round NOT LIKE 'League Phase%'
	  AND NOT EXISTS (
	      SELECT 1
	      FROM jsonb_array_elements_text(
	          COALESCE(
	              (SELECT c2.structure_config->'skip_rounds'
	               FROM competitions c2
	               JOIN competition_stages cs2 ON cs2.competition_id = c2.id AND cs2.slug = 'main'
	               WHERE c2.slug = $1 AND c2.season = $2),
	              '[]'::jsonb
	          )
	      ) AS prefix
	      WHERE m.round LIKE (prefix || '%')
	  )
	ORDER BY m.round, m.scheduled_at
`

const sqlTopScorers = `
	SELECT
		a.id, a.name,
		t.id, t.name, t.colors,
		ass.goals, ass.assists, ass.own_goals, ass.penalty_goals
	FROM athlete_season_stats ass
	JOIN athletes     a ON a.id = ass.athlete_id
	JOIN competitions c ON c.id = ass.competition_id AND c.slug = $1
	LEFT JOIN teams   t ON t.id = a.current_team_id
	WHERE ass.season = $2 AND ass.goals > 0
	ORDER BY ass.goals DESC, ass.assists DESC
	LIMIT $3
`

const sqlTopCards = `
	SELECT
		a.id, a.name,
		t.id, t.name, t.colors,
		ass.yellow_cards, ass.red_cards
	FROM athlete_season_stats ass
	JOIN athletes     a ON a.id = ass.athlete_id
	JOIN competitions c ON c.id = ass.competition_id AND c.slug = $1
	LEFT JOIN teams   t ON t.id = a.current_team_id
	WHERE ass.season = $2 AND (ass.yellow_cards > 0 OR ass.red_cards > 0)
	ORDER BY ass.red_cards DESC, ass.yellow_cards DESC
	LIMIT $3
`
