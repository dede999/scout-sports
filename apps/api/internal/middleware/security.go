package middleware

import "net/http"

// SecurityHeaders adiciona headers de segurança a todas as respostas.
// Deve ser o primeiro middleware na cadeia após RequestID.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' https://pagead2.googlesyndication.com; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: https://cdn.scout.app; "+
				"connect-src 'self' wss://api.scout.app; "+
				"frame-ancestors 'none'",
		)
		next.ServeHTTP(w, r)
	})
}
