package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/pkg/respond"
)

type competitionStore interface {
	ListAll(ctx context.Context) ([]domain.CompetitionMeta, error)
	GetSeasonInfo(ctx context.Context, slug string, season int) (*domain.CompetitionSeason, error)
	GetRounds(ctx context.Context, slug string, season int) ([]domain.KnockoutRound, error)
	ListTopScorers(ctx context.Context, slug string, season, limit int) ([]domain.TopScorer, error)
	ListTopCards(ctx context.Context, slug string, season, limit int) ([]domain.TopCard, error)
}

type CompetitionsHandler struct {
	competitions competitionStore
}

func NewCompetitionsHandler(competitions competitionStore) *CompetitionsHandler {
	return &CompetitionsHandler{competitions: competitions}
}

func (h *CompetitionsHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Get("/{slug}/season/{season}", h.getSeason)
	r.Get("/{slug}/rounds", h.getRounds)
	r.Get("/{slug}/scorers", h.getScorers)
	r.Get("/{slug}/cards", h.getCards)
	return r
}

// GET /v1/competitions
func (h *CompetitionsHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.competitions.ListAll(r.Context())
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, items)
}

// GET /v1/competitions/{slug}/season/{season}
func (h *CompetitionsHandler) getSeason(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	season, err := strconv.Atoi(chi.URLParam(r, "season"))
	if err != nil {
		respond.DomainErr(w, fmt.Errorf("%w: season must be a number", domain.ErrInvalidInput))
		return
	}

	cs, err := h.competitions.GetSeasonInfo(r.Context(), slug, season)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, cs)
}

// GET /v1/competitions/{slug}/scorers?season=N&limit=N
func (h *CompetitionsHandler) getScorers(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	q := r.URL.Query()

	season, err := strconv.Atoi(q.Get("season"))
	if err != nil || season == 0 {
		respond.DomainErr(w, fmt.Errorf("%w: season query param required", domain.ErrInvalidInput))
		return
	}

	limit := 20
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 50 {
		limit = l
	}

	scorers, err := h.competitions.ListTopScorers(r.Context(), slug, season, limit)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, scorers)
}

// GET /v1/competitions/{slug}/rounds?season=N
func (h *CompetitionsHandler) getRounds(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	season, err := strconv.Atoi(r.URL.Query().Get("season"))
	if err != nil || season == 0 {
		respond.DomainErr(w, fmt.Errorf("%w: season query param required", domain.ErrInvalidInput))
		return
	}

	rounds, err := h.competitions.GetRounds(r.Context(), slug, season)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, rounds)
}

// GET /v1/competitions/{slug}/cards?season=N&limit=N
func (h *CompetitionsHandler) getCards(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	q := r.URL.Query()

	season, err := strconv.Atoi(q.Get("season"))
	if err != nil || season == 0 {
		respond.DomainErr(w, fmt.Errorf("%w: season query param required", domain.ErrInvalidInput))
		return
	}

	limit := 10
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 30 {
		limit = l
	}

	cards, err := h.competitions.ListTopCards(r.Context(), slug, season, limit)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, cards)
}
