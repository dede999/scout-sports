package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/pkg/respond"
)

type teamStore interface {
	GetByID(ctx context.Context, id string) (*domain.Team, error)
	GetSportName(ctx context.Context, teamID string) (string, error)
	ListHistory(ctx context.Context, teamID string) ([]domain.TeamSeasonGroup, error)
}

type TeamHandler struct {
	teams teamStore
}

func NewTeamHandler(teams teamStore) *TeamHandler {
	return &TeamHandler{teams: teams}
}

func (h *TeamHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/{id}", h.get)
	return r
}

func (h *TeamHandler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	team, err := h.teams.GetByID(r.Context(), id)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}

	sportName, err := h.teams.GetSportName(r.Context(), id)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}

	history, err := h.teams.ListHistory(r.Context(), id)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}

	respond.JSON(w, http.StatusOK, domain.TeamHistory{
		Team:      *team,
		SportName: sportName,
		History:   history,
	})
}
