package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/scout-app/api/internal/domain"
	scoutjwt "github.com/scout-app/api/pkg/jwt"
	"github.com/scout-app/api/pkg/respond"
)

type ctxKey string

const ctxUserID ctxKey = "user_id"

func Authenticate(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				respond.Err(w, http.StatusUnauthorized, domain.ErrUnauthorized)
				return
			}
			userID, err := scoutjwt.Parse(strings.TrimPrefix(auth, "Bearer "), secret)
			if err != nil {
				respond.Err(w, http.StatusUnauthorized, domain.ErrUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), ctxUserID, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserID(ctx context.Context) string {
	id, _ := ctx.Value(ctxUserID).(string)
	return id
}
