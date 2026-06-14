package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/internal/handler"
)

type fakeCompetitionStore struct {
	season  *domain.CompetitionSeason
	scorers []domain.TopScorer
	cards   []domain.TopCard
	rounds  []domain.KnockoutRound
	comps   []domain.CompetitionMeta
}

func (f *fakeCompetitionStore) ListAll(_ context.Context) ([]domain.CompetitionMeta, error) {
	return f.comps, nil
}
func (f *fakeCompetitionStore) GetSeasonInfo(_ context.Context, _ string, _ int) (*domain.CompetitionSeason, error) {
	if f.season == nil {
		return nil, domain.ErrNotFound
	}
	return f.season, nil
}
func (f *fakeCompetitionStore) GetRounds(_ context.Context, _ string, _ int) ([]domain.KnockoutRound, error) {
	return f.rounds, nil
}
func (f *fakeCompetitionStore) ListTopScorers(_ context.Context, _ string, _, _ int) ([]domain.TopScorer, error) {
	return f.scorers, nil
}
func (f *fakeCompetitionStore) ListTopCards(_ context.Context, _ string, _, _ int) ([]domain.TopCard, error) {
	return f.cards, nil
}

func newCompetitionsRouter(s *fakeCompetitionStore) http.Handler {
	h := handler.NewCompetitionsHandler(s)
	r := chi.NewRouter()
	r.Mount("/competitions", h.Routes())
	return r
}

func TestCompetitionsHandler_GetSeason(t *testing.T) {
	t.Run("non-numeric season returns 400", func(t *testing.T) {
		router := newCompetitionsRouter(&fakeCompetitionStore{})
		req := httptest.NewRequest(http.MethodGet, "/competitions/brasileirao-serie-a/season/abc", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("unknown slug returns 404", func(t *testing.T) {
		router := newCompetitionsRouter(&fakeCompetitionStore{season: nil})
		req := httptest.NewRequest(http.MethodGet, "/competitions/unknown/season/2025", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("valid slug and season returns 200", func(t *testing.T) {
		cs := &domain.CompetitionSeason{ID: "cid", Name: "Brasileirão", Slug: "brasileirao", Season: 2025}
		router := newCompetitionsRouter(&fakeCompetitionStore{season: cs})
		req := httptest.NewRequest(http.MethodGet, "/competitions/brasileirao/season/2025", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestCompetitionsHandler_GetScorers(t *testing.T) {
	t.Run("missing season returns 400", func(t *testing.T) {
		router := newCompetitionsRouter(&fakeCompetitionStore{})
		req := httptest.NewRequest(http.MethodGet, "/competitions/brasileirao/scorers", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("non-numeric season returns 400", func(t *testing.T) {
		router := newCompetitionsRouter(&fakeCompetitionStore{})
		req := httptest.NewRequest(http.MethodGet, "/competitions/brasileirao/scorers?season=abc", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("valid request returns 200", func(t *testing.T) {
		scorers := []domain.TopScorer{{AthleteID: "a1", AthleteName: "Hulk", Goals: 10}}
		router := newCompetitionsRouter(&fakeCompetitionStore{scorers: scorers})
		req := httptest.NewRequest(http.MethodGet, "/competitions/brasileirao/scorers?season=2025", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestCompetitionsHandler_GetRounds(t *testing.T) {
	t.Run("missing season returns 400", func(t *testing.T) {
		router := newCompetitionsRouter(&fakeCompetitionStore{})
		req := httptest.NewRequest(http.MethodGet, "/competitions/copa-do-brasil/rounds", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("valid request returns 200", func(t *testing.T) {
		router := newCompetitionsRouter(&fakeCompetitionStore{rounds: []domain.KnockoutRound{}})
		req := httptest.NewRequest(http.MethodGet, "/competitions/copa-do-brasil/rounds?season=2025", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
