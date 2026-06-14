package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/scout-app/api/internal/domain"
	"github.com/scout-app/api/internal/handler"
	"golang.org/x/crypto/bcrypt"
)

// fakeUserStore is an in-memory implementation of the userStore interface.
type fakeUserStore struct {
	byEmail map[string]*domain.User
	byID    map[string]*domain.User
	hashes  map[string]string // email → bcrypt hash
}

func newFakeUserStore() *fakeUserStore {
	return &fakeUserStore{
		byEmail: make(map[string]*domain.User),
		byID:    make(map[string]*domain.User),
		hashes:  make(map[string]string),
	}
}

func (f *fakeUserStore) Create(_ context.Context, email, hash, displayName, countryCode string) (*domain.User, error) {
	if _, exists := f.byEmail[email]; exists {
		return nil, domain.ErrConflict
	}
	u := &domain.User{
		ID:               "uid-" + email,
		Email:            email,
		DisplayName:      displayName,
		CountryCode:      countryCode,
		SubscriptionTier: "free",
	}
	f.byEmail[email] = u
	f.byID[u.ID] = u
	f.hashes[email] = hash
	return u, nil
}

func (f *fakeUserStore) GetByEmail(_ context.Context, email string) (*domain.User, string, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return nil, "", domain.ErrNotFound
	}
	return u, f.hashes[email], nil
}

func (f *fakeUserStore) GetByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (f *fakeUserStore) Delete(_ context.Context, id string) error {
	u, ok := f.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	delete(f.byEmail, u.Email)
	delete(f.hashes, u.Email)
	delete(f.byID, id)
	return nil
}

const testSecret = "test-jwt-secret"

func newAuthRouter(s *fakeUserStore) http.Handler {
	h := handler.NewAuthHandler(s, testSecret, time.Hour)
	return h.Routes(testSecret)
}

func postJSON(t *testing.T, router http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAuthHandler_Register(t *testing.T) {
	cases := []struct {
		name     string
		body     domain.RegisterRequest
		wantCode int
	}{
		{
			"valid registration",
			domain.RegisterRequest{Email: "a@b.com", Password: "pass1234", DisplayName: "Alice"},
			http.StatusCreated,
		},
		{
			"empty email",
			domain.RegisterRequest{Email: "", Password: "pass1234", DisplayName: "Alice"},
			http.StatusBadRequest,
		},
		{
			"password too short",
			domain.RegisterRequest{Email: "a@b.com", Password: "short", DisplayName: "Alice"},
			http.StatusBadRequest,
		},
		{
			"missing display name",
			domain.RegisterRequest{Email: "a@b.com", Password: "pass1234", DisplayName: ""},
			http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := newAuthRouter(newFakeUserStore())
			rec := postJSON(t, router, "/register", tc.body)
			assert.Equal(t, tc.wantCode, rec.Code)
		})
	}

	t.Run("duplicate email returns 409", func(t *testing.T) {
		s := newFakeUserStore()
		router := newAuthRouter(s)
		body := domain.RegisterRequest{Email: "dup@b.com", Password: "pass1234", DisplayName: "Bob"}
		rec := postJSON(t, router, "/register", body)
		require.Equal(t, http.StatusCreated, rec.Code)

		rec2 := postJSON(t, router, "/register", body)
		assert.Equal(t, http.StatusConflict, rec2.Code)
	})

	t.Run("response contains token and user", func(t *testing.T) {
		router := newAuthRouter(newFakeUserStore())
		rec := postJSON(t, router, "/register", domain.RegisterRequest{
			Email: "tok@b.com", Password: "pass1234", DisplayName: "Tok",
		})
		require.Equal(t, http.StatusCreated, rec.Code)

		var resp struct {
			Data domain.AuthResponse `json:"data"`
		}
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.NotEmpty(t, resp.Data.Token)
		assert.Equal(t, "tok@b.com", resp.Data.User.Email)
	})
}

func TestAuthHandler_Login(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-pass"), bcrypt.MinCost)
	s := newFakeUserStore()
	_, _ = s.Create(context.Background(), "user@b.com", string(hash), "User", "BR")
	router := newAuthRouter(s)

	t.Run("valid credentials return token", func(t *testing.T) {
		rec := postJSON(t, router, "/login", domain.LoginRequest{
			Email: "user@b.com", Password: "correct-pass",
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var resp struct {
			Data domain.AuthResponse `json:"data"`
		}
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.NotEmpty(t, resp.Data.Token)
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		rec := postJSON(t, router, "/login", domain.LoginRequest{
			Email: "user@b.com", Password: "wrong",
		})
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("unknown email returns same 401 (no user enumeration)", func(t *testing.T) {
		rec := postJSON(t, router, "/login", domain.LoginRequest{
			Email: "ghost@b.com", Password: "whatever",
		})
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestAuthHandler_Me(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("pass1234"), bcrypt.MinCost)
	s := newFakeUserStore()
	_, _ = s.Create(context.Background(), "me@b.com", string(hash), "Me", "BR")
	router := newAuthRouter(s)

	t.Run("no token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("valid token returns user", func(t *testing.T) {
		// Register to get a real token
		regRec := postJSON(t, router, "/register", domain.RegisterRequest{
			Email: "metoken@b.com", Password: "pass1234", DisplayName: "MeToken",
		})
		require.Equal(t, http.StatusCreated, regRec.Code)
		var regResp struct {
			Data domain.AuthResponse `json:"data"`
		}
		require.NoError(t, json.NewDecoder(regRec.Body).Decode(&regResp))

		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		req.Header.Set("Authorization", "Bearer "+regResp.Data.Token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
