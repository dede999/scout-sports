package apifootball

import "sort"

func compareThirdPlace(a, b GroupTeamStanding) int {
	if a.Points != b.Points {
		return a.Points - b.Points
	}
	gdA := a.GoalsFor - a.GoalsAgainst
	gdB := b.GoalsFor - b.GoalsAgainst
	if gdA != gdB {
		return gdA - gdB
	}
	return a.GoalsFor - b.GoalsFor
}

func sortThirdPlaceRanking(rows []GroupTeamStanding) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].RankInGroup != rows[j].RankInGroup {
			return rows[i].RankInGroup < rows[j].RankInGroup
		}
		return compareThirdPlace(rows[i], rows[j]) > compareThirdPlace(rows[j], rows[i])
	})
}

func sortThirdPlaceByStats(rows []GroupTeamStanding) {
	sort.Slice(rows, func(i, j int) bool {
		return compareThirdPlace(rows[i], rows[j]) > compareThirdPlace(rows[j], rows[i])
	})
}

func buildThirdPlaceRanking(rankingRows, groupRows []GroupTeamStanding) []GroupTeamStanding {
	if len(rankingRows) > 0 {
		sortThirdPlaceRanking(rankingRows)
		if len(rankingRows) >= 12 {
			return rankingRows[:12]
		}
	}

	seen := make(map[int]struct{}, len(rankingRows))
	for _, r := range rankingRows {
		seen[r.TeamAPIID] = struct{}{}
	}

	var fallback []GroupTeamStanding
	for _, r := range groupRows {
		if r.RankInGroup != 3 {
			continue
		}
		if _, ok := seen[r.TeamAPIID]; ok {
			continue
		}
		fallback = append(fallback, r)
	}
	sortThirdPlaceByStats(fallback)

	if len(rankingRows) == 0 {
		if len(fallback) > 12 {
			return fallback[:12]
		}
		return fallback
	}

	merged := append(append([]GroupTeamStanding{}, rankingRows...), fallback...)
	if len(merged) > 12 {
		return merged[:12]
	}
	return merged
}

func assignSequentialWCRanks(rows []GroupTeamStanding) {
	for i := range rows {
		rows[i].RankInGroup = i + 1
	}
}
