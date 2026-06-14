package store

const sqlStandingsByStage = `
	SELECT
		st.id, st.stage_id, st.team_id,
		st.rank_overall, st.rank_in_group, st.group_name, st.seed,
		st.played, st.wins, st.draws, st.losses,
		st.goals_for, st.goals_against, st.goal_diff, st.points,
		st.form, st.clinched, st.zone_id, st.wc_rank,
		st.bracket_partition, st.extra_stats,
		t.id, t.name, t.abbr, t.colors, t.crest_url,
		sz.color AS zone_color,
		sz.name  AS zone_name
	FROM standings st
	JOIN teams t ON t.id = st.team_id
	LEFT JOIN standing_zones sz ON sz.id = st.zone_id
	WHERE st.stage_id = $1
	ORDER BY st.rank_overall ASC NULLS LAST, st.points DESC, st.goal_diff DESC
`
