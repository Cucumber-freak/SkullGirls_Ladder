package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dogwelder/go-glicko-ladder/internal/middleware"
	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockAuthService is a mock implementation of service.AuthService
type mockAuthService struct {
	mock.Mock
}

func (m *mockAuthService) GetSteamLoginURL() string {
	args := m.Called()
	return args.String(0)
}

func (m *mockAuthService) ValidateCallback(r *http.Request) (string, error) {
	args := m.Called(r)
	return args.String(0), args.Error(1)
}

func (m *mockAuthService) GetOrCreatePlayer(ctx context.Context, steamID string) (*models.Player, error) {
	args := m.Called(ctx, steamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Player), args.Error(1)
}

func (m *mockAuthService) GenerateJWT(steamID string) (string, error) {
	args := m.Called(steamID)
	return args.String(0), args.Error(1)
}

func (m *mockAuthService) ValidateJWT(tokenStr string) (string, error) {
	args := m.Called(tokenStr)
	return args.String(0), args.Error(1)
}

func TestAuthHandler_Me(t *testing.T) {
	mockAuth := new(mockAuthService)
	h := NewAuthHandler(mockAuth, "http://localhost:3000")

	t.Run("success", func(t *testing.T) {
		steamID := "76561198000000000"
		player := &models.Player{SteamID: steamID, DisplayName: "Me"}
		
		mockAuth.On("GetOrCreatePlayer", mock.Anything, steamID).Return(player, nil).Once()

		req, _ := http.NewRequest("GET", "/api/auth/me", nil)
		ctx := context.WithValue(req.Context(), middleware.ContextKeySteamID, steamID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.Me(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp models.Player
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, steamID, resp.SteamID)
		mockAuth.AssertExpectations(t)
	})

	t.Run("unauthorized", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/auth/me", nil)
		rr := httptest.NewRecorder()
		h.Me(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
}

func TestAuthHandler_Login(t *testing.T) {
	mockAuth := new(mockAuthService)
	h := NewAuthHandler(mockAuth, "http://localhost:3000")

	t.Run("redirect to steam", func(t *testing.T) {
		loginURL := "https://steamcommunity.com/openid/login?..."
		mockAuth.On("GetSteamLoginURL").Return(loginURL).Once()

		req, _ := http.NewRequest("GET", "/api/auth/login", nil)
		rr := httptest.NewRecorder()
		h.SteamLogin(rr, req)

		assert.Equal(t, http.StatusFound, rr.Code)
		assert.Equal(t, loginURL, rr.Header().Get("Location"))
		mockAuth.AssertExpectations(t)
	})
}

func TestAuthHandler_Callback(t *testing.T) {
	mockAuth := new(mockAuthService)
	frontendURL := "http://localhost:3000"
	h := NewAuthHandler(mockAuth, frontendURL)

	t.Run("success", func(t *testing.T) {
		steamID := "76561198000000000"
		token := "jwt-token"
		player := &models.Player{SteamID: steamID}
		
		mockAuth.On("ValidateCallback", mock.Anything).Return(steamID, nil).Once()
		mockAuth.On("GetOrCreatePlayer", mock.Anything, steamID).Return(player, nil).Once()
		mockAuth.On("GenerateJWT", steamID).Return(token, nil).Once()

		req, _ := http.NewRequest("GET", "/api/auth/callback?openid.mode=id_res&...", nil)
		rr := httptest.NewRecorder()
		h.SteamCallback(rr, req)

		assert.Equal(t, http.StatusFound, rr.Code)
		assert.Equal(t, frontendURL, rr.Header().Get("Location"))
		
		cookies := rr.Result().Cookies()
		found := false
		for _, c := range cookies {
			if c.Name == "token" && c.Value == token {
				found = true
				break
			}
		}
		assert.True(t, found, "token cookie not found")
		mockAuth.AssertExpectations(t)
	})

	t.Run("error validation", func(t *testing.T) {
		mockAuth.On("ValidateCallback", mock.Anything).Return("", errors.New("invalid")).Once()

		req, _ := http.NewRequest("GET", "/api/auth/callback", nil)
		rr := httptest.NewRecorder()
		h.SteamCallback(rr, req)

		assert.Equal(t, http.StatusFound, rr.Code)
		assert.Equal(t, frontendURL+"?error=auth_failed", rr.Header().Get("Location"))
	})
}
