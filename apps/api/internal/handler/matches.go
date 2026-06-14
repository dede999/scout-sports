package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/internal/store"
	"github.com/scout-app/api/pkg/respond"
)

type matchStore interface {
	List(ctx context.Context, f store.MatchFilter) ([]domain.Match, error)
	GetByID(ctx context.Context, id string) (*domain.Match, error)
}

type MatchHandler struct {
	matches matchStore
}

func NewMatchHandler(matches matchStore) *MatchHandler {
	return &MatchHandler{matches: matches}
}

func (h *MatchHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Get("/{id}", h.get)
	return r
}

func (h *MatchHandler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.MatchFilter{}

	if status := q.Get("status"); status != "" {
		switch domain.MatchStatus(status) {
		case domain.MatchStatusLive, domain.MatchStatusHalftime,
			domain.MatchStatusScheduled, domain.MatchStatusFinished:
			f.Status = status
		}
	}

	if dateStr := q.Get("date"); dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := d.UTC()
			end := start.Add(24 * time.Hour)
			f.DateStart = &start
			f.DateEnd = &end
		}
	} else if q.Get("today") == "1" {
		start := time.Now().UTC().Truncate(24 * time.Hour)
		end := start.Add(24 * time.Hour)
		f.DateStart = &start
		f.DateEnd = &end
	}

	if fromStr := q.Get("from_date"); fromStr != "" {
		if d, err := time.Parse("2006-01-02", fromStr); err == nil {
			start := d.UTC()
			f.DateFrom = &start
		}
	}

	f.CompetitionID = q.Get("competition_id")
	f.OrderDesc = q.Get("order") == "desc"

	if lim, err := strconv.Atoi(q.Get("limit")); err == nil {
		f.Limit = lim
	}

	matches, err := h.matches.List(r.Context(), f)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, matches)
}

func (h *MatchHandler) get(w http.ResponseWriter, r *http.Request) {
	match, err := h.matches.GetByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, match)
}
