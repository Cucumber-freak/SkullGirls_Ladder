package handler

import (
	"net/http"
	"strconv"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/dogwelder/go-glicko-ladder/internal/service"
	"github.com/go-chi/chi/v5"
)

type PlayerHandler struct {
	ladder service.LadderService
}

func NewPlayerHandler(ladder service.LadderService) *PlayerHandler {
	return &PlayerHandler{ladder: ladder}
}

// GetLeaderboard returns a paginated list of players sorted by rating.
func (h *PlayerHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)

	players, total, err := h.ladder.GetLeaderboard(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch leaderboard")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"players": players,
		"total":   total,
	})
}

// GetPlayer returns a single player by Steam ID.
func (h *PlayerHandler) GetPlayer(w http.ResponseWriter, r *http.Request) {
	steamID := chi.URLParam(r, "steamId")

	player, err := h.ladder.GetPlayer(r.Context(), steamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch player")
		return
	}
	if player == nil {
		writeError(w, http.StatusNotFound, "player not found")
		return
	}

	writeJSON(w, http.StatusOK, player)
}

// GetPlayerMatches returns recent matches for a given player.
func (h *PlayerHandler) GetPlayerMatches(w http.ResponseWriter, r *http.Request) {
	steamID := chi.URLParam(r, "steamId")
	limit := queryInt(r, "limit", 10)

	matches, err := h.ladder.GetPlayerMatches(r.Context(), steamID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch matches")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"matches": matches,
	})
}

// GetStats returns aggregate ladder statistics.
func (h *PlayerHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.ladder.GetStats(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get stats")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *PlayerHandler) SearchPlayers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		writeJSON(w, http.StatusOK, []models.Player{})
		return
	}

	players, err := h.ladder.SearchPlayers(r.Context(), query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to search players")
		return
	}

	writeJSON(w, http.StatusOK, players)
}

// queryInt parses an integer query parameter with a fallback default.
func queryInt(r *http.Request, key string, defaultVal int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return defaultVal
	}
	return n
}
