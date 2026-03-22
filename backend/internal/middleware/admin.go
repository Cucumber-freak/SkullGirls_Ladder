package middleware

import (
	"net/http"
)

// RequireAdmin gates access behind the admin toggle.
// When disabled, all requests receive 403.
func RequireAdmin(enabled bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !enabled {
				writeError(w, http.StatusForbidden, "admin access disabled")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
