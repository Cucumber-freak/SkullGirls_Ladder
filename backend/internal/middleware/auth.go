package middleware

import (
	"context"
	"encoding/json"
	"net/http"
)

type contextKey string

const ContextKeySteamID contextKey = "steam_id"

// AuthServiceInterface validates JWT tokens.
type AuthServiceInterface interface {
	ValidateJWT(token string) (string, error)
}

// RequireAuth rejects requests without a valid JWT in the "token" cookie.
func RequireAuth(authService AuthServiceInterface) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("token")
			if err != nil {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			steamID, err := authService.ValidateJWT(cookie.Value)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			ctx := context.WithValue(r.Context(), ContextKeySteamID, steamID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetSteamID extracts the authenticated Steam ID from the request context.
func GetSteamID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ContextKeySteamID).(string)
	return id, ok
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
