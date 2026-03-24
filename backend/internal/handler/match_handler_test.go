package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dogwelder/go-glicko-ladder/internal/middleware"
	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMatchHandler_ReportMatch(t *testing.T) {
	mockService := new(mockLadderService)
	h := NewMatchHandler(mockService)

	t.Run("success", func(t *testing.T) {
		steamID := "player1"
		reqBody := models.MatchRequest{
			OpponentSteamID:   "player2",
			WinnerSteamID:     "player1",
			PlayerCharacter:   "filia",
			OpponentCharacter: "cerebella",
		}
		body, _ := json.Marshal(reqBody)

		match := &models.Match{
			Player1SteamID: "player1",
			Player2SteamID: "player2",
			WinnerSteamID:  "player1",
		}

		mockService.On("ProcessMatch", mock.Anything, steamID, reqBody.OpponentSteamID, reqBody.WinnerSteamID, reqBody.PlayerCharacter, reqBody.OpponentCharacter).
			Return(match, nil).Once()

		req, _ := http.NewRequest("POST", "/matches", bytes.NewBuffer(body))
		// Mock auth context
		ctx := context.WithValue(req.Context(), middleware.ContextKeySteamID, steamID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.ReportMatch(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var resp models.Match
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, "player1", resp.Player1SteamID)
		mockService.AssertExpectations(t)
	})

	t.Run("unauthorized", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/matches", nil)
		rr := httptest.NewRecorder()
		h.ReportMatch(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
}

func TestMatchHandler_GetRecentMatches(t *testing.T) {
	mockService := new(mockLadderService)
	h := NewMatchHandler(mockService)

	t.Run("success", func(t *testing.T) {
		matches := []models.Match{{Player1SteamID: "1"}, {Player1SteamID: "2"}}
		mockService.On("GetRecentMatches", mock.Anything, 20).Return(matches, nil).Once()

		req, _ := http.NewRequest("GET", "/matches/recent", nil)
		rr := httptest.NewRecorder()
		h.GetRecentMatches(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockService.AssertExpectations(t)
	})
}
