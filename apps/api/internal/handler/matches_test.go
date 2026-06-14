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
	"github.com/scout-app/api/internal/store"
)

type fakeMatchStore struct {
	matches []domain.Match
	byID    map[string]*domain.Match
	lastFilter store.MatchFilter
}

func (f *fakeMatchStore) List(_ context.Context, filter store.MatchFilter) ([]domain.Match, error) {
	f.lastFilter = filter
	return f.matches, nil
}

func (f *fakeMatchStore) GetByID(_ context.Context, id string) (*domain.Match, error) {
	m, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return m, nil
}

func newMatchRouter(s *fakeMatchStore) http.Handler {
	h := handler.NewMatchHandler(s)
	r := chi.NewRouter()
	r.Mount("/matches", h.Routes())
	return r
}

func TestMatchHandler_List_StatusFilter(t *testing.T) {
	cases := []struct {
		name       string
		query      string
		wantStatus string
	}{
		{"live status accepted", "?status=live", "live"},
		{"finished status accepted", "?status=finished", "finished"},
		{"invalid status ignored", "?status=invalid", ""},
		{"no status", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &fakeMatchStore{}
			router := newMatchRouter(s)
			req := httptest.NewRequest(http.MethodGet, "/matches"+tc.query, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tc.wantStatus, s.lastFilter.Status)
		})
	}
}

func TestMatchHandler_List_DateFilter(t *testing.T) {
	t.Run("valid date sets date window", func(t *testing.T) {
		s := &fakeMatchStore{}
		router := newMatchRouter(s)
		req := httptest.NewRequest(http.MethodGet, "/matches?date=2025-06-01", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		require.NotNil(t, s.lastFilter.DateStart)
		assert.Equal(t, 2025, s.lastFilter.DateStart.Year())
	})

	t.Run("invalid date is ignored", func(t *testing.T) {
		s := &fakeMatchStore{}
		router := newMatchRouter(s)
		req := httptest.NewRequest(http.MethodGet, "/matches?date=not-a-date", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Nil(t, s.lastFilter.DateStart)
	})

	t.Run("today=1 sets today window", func(t *testing.T) {
		s := &fakeMatchStore{}
		router := newMatchRouter(s)
		req := httptest.NewRequest(http.MethodGet, "/matches?today=1", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		assert.NotNil(t, s.lastFilter.DateStart)
	})
}

func TestMatchHandler_Get(t *testing.T) {
	t.Run("unknown id returns 404", func(t *testing.T) {
		s := &fakeMatchStore{byID: map[string]*domain.Match{}}
		router := newMatchRouter(s)
		req := httptest.NewRequest(http.MethodGet, "/matches/nope", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("known id returns 200", func(t *testing.T) {
		ht := &domain.Team{ID: "t1", Name: "Flamengo"}
		at := &domain.Team{ID: "t2", Name: "Palmeiras"}
		m := &domain.Match{ID: "m1", HomeTeam: ht, AwayTeam: at}
		s := &fakeMatchStore{byID: map[string]*domain.Match{"m1": m}}
		router := newMatchRouter(s)
		req := httptest.NewRequest(http.MethodGet, "/matches/m1", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
