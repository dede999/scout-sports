package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/scout-app/api/internal/middleware"
)

func TestSecurityHeaders(t *testing.T) {
	handler := middleware.SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	tests := []struct{ header, want string }{
		{"X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "DENY"},
		{"X-XSS-Protection", "1; mode=block"},
		{"Referrer-Policy", "strict-origin-when-cross-origin"},
	}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			assert.Equal(t, tt.want, w.Header().Get(tt.header))
		})
	}

	t.Run("HSTS present", func(t *testing.T) {
		assert.NotEmpty(t, w.Header().Get("Strict-Transport-Security"))
	})
	t.Run("CSP has frame-ancestors none", func(t *testing.T) {
		assert.Contains(t, w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")
	})
	t.Run("CSP has no unsafe-eval", func(t *testing.T) {
		assert.NotContains(t, w.Header().Get("Content-Security-Policy"), "unsafe-eval")
	})
}
