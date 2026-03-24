package handler

import (
	"encoding/json"
	"net/http"

	"github.com/dogwelder/go-glicko-ladder/internal/glicko2"
	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/dogwelder/go-glicko-ladder/internal/repository"
	"github.com/dogwelder/go-glicko-ladder/internal/service"
	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	ladder  service.LadderService
	players repository.PlayerRepository
}

func NewAdminHandler(ladder service.LadderService, players repository.PlayerRepository) *AdminHandler {
	return &AdminHandler{ladder: ladder, players: players}
}

// AddPlayer manually registers a player with default Glicko-2 values.
func (h *AdminHandler) AddPlayer(w http.ResponseWriter, r *http.Request) {
	var req models.AdminPlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	player := &models.Player{
		SteamID:     req.SteamID,
		DisplayName: req.DisplayName,
		Rating:      glicko2.DefaultRating,
		RD:          glicko2.DefaultRD,
		Volatility:  glicko2.DefaultVolatility,
		DanisenRank: 6,
	}

	if err := h.players.Create(r.Context(), player); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create player")
		return
	}

	writeJSON(w, http.StatusCreated, player)
}

// SubmitMatch processes an admin-submitted match between two specified players.
func (h *AdminHandler) SubmitMatch(w http.ResponseWriter, r *http.Request) {
	var req models.AdminMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	match, err := h.ladder.ProcessMatch(r.Context(), req.Player1SteamID, req.Player2SteamID, req.WinnerSteamID, req.Player1Character, req.Player2Character)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, match)
}

// ResetPlayer resets a player's rating to defaults.
func (h *AdminHandler) ResetPlayer(w http.ResponseWriter, r *http.Request) {
	steamID := chi.URLParam(r, "steamId")

	if err := h.players.ResetRating(r.Context(), steamID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reset player")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "player reset"})
}

// DeletePlayer removes a player from the ladder.
func (h *AdminHandler) DeletePlayer(w http.ResponseWriter, r *http.Request) {
	steamID := chi.URLParam(r, "steamId")

	if err := h.players.Delete(r.Context(), steamID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete player")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "player deleted"})
}
