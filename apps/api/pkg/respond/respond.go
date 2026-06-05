package respond

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/scout-app/api/internal/domain"
)

type envelope struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(envelope{Data: data}); err != nil {
		slog.Error("encode response", "error", err)
	}
}

func Err(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Error: err.Error()})
}

func DomainErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		Err(w, http.StatusNotFound, err)
	case errors.Is(err, domain.ErrUnauthorized):
		Err(w, http.StatusUnauthorized, err)
	case errors.Is(err, domain.ErrForbidden):
		Err(w, http.StatusForbidden, err)
	case errors.Is(err, domain.ErrInvalidInput):
		Err(w, http.StatusBadRequest, err)
	case errors.Is(err, domain.ErrConflict):
		Err(w, http.StatusConflict, err)
	default:
		slog.Error("unhandled error", "error", err)
		Err(w, http.StatusInternalServerError, domain.ErrInternalServer)
	}
}
