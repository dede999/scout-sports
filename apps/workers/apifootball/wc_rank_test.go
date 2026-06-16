package apifootball

import "testing"

func TestBuildThirdPlaceRanking_sortsByAPIRank(t *testing.T) {
	ranking := []GroupTeamStanding{
		{TeamAPIID: 1, RankInGroup: 2, Points: 4},
		{TeamAPIID: 2, RankInGroup: 5, Points: 3},
		{TeamAPIID: 3, RankInGroup: 3, Points: 6},
	}
	got := buildThirdPlaceRanking(ranking, nil)
	if len(got) != 3 {
		t.Fatalf("want 3 rows, got %d", len(got))
	}
	if got[0].TeamAPIID != 1 || got[1].TeamAPIID != 3 || got[2].TeamAPIID != 2 {
		t.Fatalf("unexpected order: %+v", got)
	}
}

func TestBuildThirdPlaceRanking_fallbackFromGroups(t *testing.T) {
	groups := []GroupTeamStanding{
		{TeamAPIID: 10, RankInGroup: 3, Points: 6, GoalsFor: 5, GoalsAgainst: 2},
		{TeamAPIID: 11, RankInGroup: 3, Points: 3, GoalsFor: 2, GoalsAgainst: 2},
		{TeamAPIID: 12, RankInGroup: 1, Points: 9},
	}
	got := buildThirdPlaceRanking(nil, groups)
	if len(got) != 2 {
		t.Fatalf("want 2 third-place rows, got %d", len(got))
	}
	if got[0].TeamAPIID != 10 {
		t.Fatalf("higher points team should rank first, got %+v", got[0])
	}
}

func TestAssignSequentialWCRanks(t *testing.T) {
	rows := []GroupTeamStanding{{RankInGroup: 5}, {RankInGroup: 2}}
	assignSequentialWCRanks(rows)
	if rows[0].RankInGroup != 1 || rows[1].RankInGroup != 2 {
		t.Fatalf("want sequential 1..2, got %d and %d", rows[0].RankInGroup, rows[1].RankInGroup)
	}
}
