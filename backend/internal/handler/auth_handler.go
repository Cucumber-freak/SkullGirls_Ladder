package handler

import (
	"net/http"
	"time"

	"github.com/dogwelder/go-glicko-ladder/internal/middleware"
	"github.com/dogwelder/go-glicko-ladder/internal/service"
)

type AuthHandler struct {
	auth        *service.AuthService
	frontendURL string
}

func NewAuthHandler(auth *service.AuthService, frontendURL string) *AuthHandler {
	return &AuthHandler{auth: auth, frontendURL: frontendURL}
}

// SteamLogin redirects the user to the Steam OpenID login page.
func (h *AuthHandler) SteamLogin(w http.ResponseWriter, r *http.Request) {
	url := h.auth.GetSteamLoginURL()
	http.Redirect(w, r, url, http.StatusFound)
}

// SteamCallback handles the OpenID callback from Steam.
func (h *AuthHandler) SteamCallback(w http.ResponseWriter, r *http.Request) {
	steamID, err := h.auth.ValidateCallback(r)
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"?error=auth_failed", http.StatusFound)
		return
	}

	_, err = h.auth.GetOrCreatePlayer(r.Context(), steamID)
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"?error=player_create_failed", http.StatusFound)
		return
	}

	token, err := h.auth.GenerateJWT(steamID)
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"?error=token_failed", http.StatusFound)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(7 * 24 * time.Hour / time.Second),
	})

	http.Redirect(w, r, h.frontendURL, http.StatusFound)
}

// Logout clears the auth cookie.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

// Me returns the currently authenticated player.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	steamID, ok := r.Context().Value(middleware.ContextKeySteamID).(string)
	if !ok || steamID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	player, err := h.auth.GetOrCreatePlayer(r.Context(), steamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch player")
		return
	}

	writeJSON(w, http.StatusOK, player)
}
