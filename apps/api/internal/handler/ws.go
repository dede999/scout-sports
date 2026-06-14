package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/live"
)

type WSHandler struct {
	hub *live.Hub
}

func NewWSHandler(hub *live.Hub) *WSHandler {
	return &WSHandler{hub: hub}
}

func (h *WSHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/matches/{matchID}", h.serveMatch)
	return r
}

func (h *WSHandler) serveMatch(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchID")
	h.hub.Serve(w, r, matchID)
}
