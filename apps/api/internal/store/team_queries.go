package store

const sqlTeamByID = `
	SELECT id, name, abbr, colors, crest_url
	FROM teams WHERE id = $1
`

const sqlTeamSportName = `
	SELECT sp.name
	FROM teams t
	JOIN sports sp ON sp.id = t.sport_id
	WHERE t.id = $1
`

// sqlTeamHistory resolves team season stats with computed finish and is_league.
// finish: stored value takes precedence; falls back to rank from standings
//         (rank 1 → "Campeão", others → "Nº").
// is_league: standings row exists for this team, OR played >= 10 games
//            (cups rarely exceed 6–8 games per edition; leagues always have 10+).
const sqlTeamHistory = `
	SELECT
		tss.season,
		c.id, c.name, c.slug,
		COALESCE(
			tss.finish,
			CASE
				WHEN st.rank_overall IS NOT NULL AND st.rank_overall = 1 THEN 'Campeão'
				WHEN st.rank_overall IS NOT NULL THEN st.rank_overall::text || 'º'
				ELSE NULL
			END
		) AS finish,
		COALESCE(tss.final_rank, st.rank_overall) AS final_rank,
		(st.id IS NOT NULL OR COALESCE((tss.basic_stats->>'played')::int, 0) >= 10) AS is_league,
		tss.basic_stats
	FROM team_season_stats tss
	JOIN competitions c ON c.id = tss.competition_id
	LEFT JOIN competition_stages cs ON cs.competition_id = c.id AND cs.slug = 'main'
	LEFT JOIN standings st ON st.stage_id = cs.id AND st.team_id = tss.team_id
	WHERE tss.team_id = $1
	ORDER BY tss.season DESC, c.tier ASC, c.name ASC
`
