package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockLadderService is a mock implementation of service.LadderService
type mockLadderService struct {
	mock.Mock
}

func (m *mockLadderService) ProcessMatch(ctx context.Context, p1, p2, winner, p1Char, p2Char string) (*models.Match, error) {
	args := m.Called(ctx, p1, p2, winner, p1Char, p2Char)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Match), args.Error(1)
}

func (m *mockLadderService) GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, int64, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]models.Player), args.Get(1).(int64), args.Error(2)
}

func (m *mockLadderService) GetPlayer(ctx context.Context, steamID string) (*models.Player, error) {
	args := m.Called(ctx, steamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Player), args.Error(1)
}

func (m *mockLadderService) GetPlayerMatches(ctx context.Context, steamID string, limit int) ([]models.Match, error) {
	args := m.Called(ctx, steamID, limit)
	return args.Get(0).([]models.Match), args.Error(1)
}

func (m *mockLadderService) GetRecentMatches(ctx context.Context, limit int) ([]models.Match, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]models.Match), args.Error(1)
}

func (m *mockLadderService) GetStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *mockLadderService) SearchPlayers(ctx context.Context, query string) ([]models.Player, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]models.Player), args.Error(1)
}

func TestPlayerHandler_GetPlayer(t *testing.T) {
	mockService := new(mockLadderService)
	h := NewPlayerHandler(mockService)

	t.Run("success", func(t *testing.T) {
		steamID := "76561198000000000"
		player := &models.Player{SteamID: steamID, DisplayName: "Test Player"}
		
		mockService.On("GetPlayer", mock.Anything, steamID).Return(player, nil).Once()

		req, _ := http.NewRequest("GET", "/player/"+steamID, nil)
		// chi router context for URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("steamId", steamID)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.GetPlayer(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp models.Player
		err := json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, steamID, resp.SteamID)
		mockService.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		steamID := "nonexistent"
		mockService.On("GetPlayer", mock.Anything, steamID).Return(nil, nil).Once()

		req, _ := http.NewRequest("GET", "/player/"+steamID, nil)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("steamId", steamID)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.GetPlayer(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		mockService.AssertExpectations(t)
	})
}

func TestPlayerHandler_GetLeaderboard(t *testing.T) {
	mockService := new(mockLadderService)
	h := NewPlayerHandler(mockService)

	t.Run("success", func(t *testing.T) {
		players := []models.Player{{SteamID: "1", DisplayName: "P1"}, {SteamID: "2", DisplayName: "P2"}}
		mockService.On("GetLeaderboard", mock.Anything, 50, 0).Return(players, int64(2), nil).Once()

		req, _ := http.NewRequest("GET", "/leaderboard", nil)
		rr := httptest.NewRecorder()
		h.GetLeaderboard(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, float64(2), resp["total"])
		mockService.AssertExpectations(t)
	})
}

func TestPlayerHandler_SearchPlayers(t *testing.T) {
	mockService := new(mockLadderService)
	h := NewPlayerHandler(mockService)

	t.Run("success", func(t *testing.T) {
		query := "test"
		players := []models.Player{{SteamID: "1", DisplayName: "Test 1"}}
		mockService.On("SearchPlayers", mock.Anything, query).Return(players, nil).Once()

		req, _ := http.NewRequest("GET", "/players/search?q="+query, nil)
		rr := httptest.NewRecorder()
		h.SearchPlayers(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp []models.Player
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Len(t, resp, 1)
		assert.Equal(t, "Test 1", resp[0].DisplayName)
		mockService.AssertExpectations(t)
	})

	t.Run("empty query", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/players/search?q=", nil)
		rr := httptest.NewRecorder()
		h.SearchPlayers(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp []models.Player
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Len(t, resp, 0)
	})
}
