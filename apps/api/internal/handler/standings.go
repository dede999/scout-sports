package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/pkg/respond"
)

type standingsStore interface {
	ListByStage(ctx context.Context, stageID string) ([]domain.Standing, error)
}

type StandingsHandler struct {
	standings standingsStore
}

func NewStandingsHandler(standings standingsStore) *StandingsHandler {
	return &StandingsHandler{standings: standings}
}

func (h *StandingsHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/{stage_id}", h.getByStage)
	return r
}

func (h *StandingsHandler) getByStage(w http.ResponseWriter, r *http.Request) {
	standings, err := h.standings.ListByStage(r.Context(), chi.URLParam(r, "stage_id"))
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, standings)
}
