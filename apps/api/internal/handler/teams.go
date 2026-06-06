package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/internal/store"
	"github.com/scout-app/api/pkg/respond"
)

type TeamHandler struct {
	teams *store.TeamStore
}

func NewTeamHandler(teams *store.TeamStore) *TeamHandler {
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

	history, err := h.teams.ListHistory(r.Context(), id)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}

	respond.JSON(w, http.StatusOK, domain.TeamHistory{
		Team:    *team,
		History: history,
	})
}
