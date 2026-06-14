package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/internal/middleware"
	scoutjwt "github.com/scout-app/api/pkg/jwt"
	"github.com/scout-app/api/pkg/respond"
	"golang.org/x/crypto/bcrypt"
)

type userStore interface {
	Create(ctx context.Context, email, hash, displayName, countryCode string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, string, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Delete(ctx context.Context, id string) error
}

type AuthHandler struct {
	users     userStore
	jwtSecret string
	jwtExpiry time.Duration
}

func NewAuthHandler(users userStore, jwtSecret string, jwtExpiry time.Duration) *AuthHandler {
	return &AuthHandler{users: users, jwtSecret: jwtSecret, jwtExpiry: jwtExpiry}
}

func (h *AuthHandler) Routes(secret string) http.Handler {
	r := chi.NewRouter()
	r.Post("/register", h.register)
	r.Post("/login", h.login)
	r.With(middleware.Authenticate(secret)).Get("/me", h.me)
	r.With(middleware.Authenticate(secret)).Delete("/me", h.deleteAccount)
	return r
}

func (h *AuthHandler) register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Err(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}
	if req.Email == "" || len(req.Password) < 8 || req.DisplayName == "" {
		respond.Err(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respond.Err(w, http.StatusInternalServerError, domain.ErrInternalServer)
		return
	}

	cc := req.CountryCode
	if cc == "" {
		cc = "BRA"
	}

	user, err := h.users.Create(r.Context(), req.Email, string(hash), req.DisplayName, cc)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}

	token, err := scoutjwt.Create(user.ID, h.jwtSecret, h.jwtExpiry)
	if err != nil {
		respond.Err(w, http.StatusInternalServerError, domain.ErrInternalServer)
		return
	}

	respond.JSON(w, http.StatusCreated, domain.AuthResponse{Token: token, User: *user})
}

func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Err(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	user, hash, err := h.users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		// Generic error to prevent user enumeration
		respond.Err(w, http.StatusUnauthorized, domain.ErrUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		respond.Err(w, http.StatusUnauthorized, domain.ErrUnauthorized)
		return
	}

	token, err := scoutjwt.Create(user.ID, h.jwtSecret, h.jwtExpiry)
	if err != nil {
		respond.Err(w, http.StatusInternalServerError, domain.ErrInternalServer)
		return
	}

	respond.JSON(w, http.StatusOK, domain.AuthResponse{Token: token, User: *user})
}

func (h *AuthHandler) me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		respond.DomainErr(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, user)
}

func (h *AuthHandler) deleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if err := h.users.Delete(r.Context(), userID); err != nil {
		respond.DomainErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
