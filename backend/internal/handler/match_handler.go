package handler

import (
	"encoding/json"
	"net/http"

	"github.com/dogwelder/go-glicko-ladder/internal/middleware"
	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/dogwelder/go-glicko-ladder/internal/service"
)

type MatchHandler struct {
	ladder *service.LadderService
}

func NewMatchHandler(ladder *service.LadderService) *MatchHandler {
	return &MatchHandler{ladder: ladder}
}

// ReportMatch processes a match reported by an authenticated user.
func (h *MatchHandler) ReportMatch(w http.ResponseWriter, r *http.Request) {
	steamID, ok := r.Context().Value(middleware.ContextKeySteamID).(string)
	if !ok || steamID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.MatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	match, err := h.ladder.ProcessMatch(r.Context(), steamID, req.OpponentSteamID, req.WinnerSteamID, req.PlayerCharacter, req.OpponentCharacter)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, match)
}

// GetRecentMatches returns the most recent matches across all players.
func (h *MatchHandler) GetRecentMatches(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20)

	matches, err := h.ladder.GetRecentMatches(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch matches")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"matches": matches,
	})
}
