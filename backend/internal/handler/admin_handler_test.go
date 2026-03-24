package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockPlayerRepo - это мок для репозитория игроков.
// Он позволяет нам имитировать поведение базы данных без реального подключения к ней.
type mockPlayerRepo struct {
	mock.Mock
}

func (m *mockPlayerRepo) GetByID(ctx context.Context, steamID string) (*models.Player, error) {
	args := m.Called(ctx, steamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Player), args.Error(1)
}

func (m *mockPlayerRepo) Create(ctx context.Context, player *models.Player) error {
	args := m.Called(ctx, player)
	return args.Error(0)
}

func (m *mockPlayerRepo) Update(ctx context.Context, player *models.Player) error {
	args := m.Called(ctx, player)
	return args.Error(0)
}

func (m *mockPlayerRepo) GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]models.Player), args.Error(1)
}

func (m *mockPlayerRepo) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockPlayerRepo) Delete(ctx context.Context, steamID string) error {
	args := m.Called(ctx, steamID)
	return args.Error(0)
}

func (m *mockPlayerRepo) ResetRating(ctx context.Context, steamID string) error {
	args := m.Called(ctx, steamID)
	return args.Error(0)
}

func (m *mockPlayerRepo) Search(ctx context.Context, query string, limit int) ([]models.Player, error) {
	args := m.Called(ctx, query, limit)
	return args.Get(0).([]models.Player), args.Error(1)
}

func TestAdminHandler_AddPlayer(t *testing.T) {
	// Подготовка: создаем моки и сам хэндлер
	mockService := new(mockLadderService)
	mockRepo := new(mockPlayerRepo)
	h := NewAdminHandler(mockService, mockRepo)

	t.Run("success", func(t *testing.T) {
		// Данные для запроса
		reqBody := models.AdminPlayerRequest{
			SteamID:     "123",
			DisplayName: "Test Player",
		}
		body, _ := json.Marshal(reqBody)

		// Настройка ожиданий мока: мы ожидаем вызов Create с любым контекстом и указателем на игрока
		mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Player")).Return(nil).Once()

		// Создаем HTTP запрос
		req, _ := http.NewRequest("POST", "/admin/players", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		// Вызываем тестируемый метод
		h.AddPlayer(rr, req)

		// Проверки (Assertions)
		assert.Equal(t, http.StatusCreated, rr.Code)
		var resp models.Player
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, "123", resp.SteamID)
		
		// Проверяем, что все ожидания мока выполнены
		mockRepo.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		// Отправляем некорректный JSON
		req, _ := http.NewRequest("POST", "/admin/players", bytes.NewBufferString("invalid"))
		rr := httptest.NewRecorder()

		h.AddPlayer(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("db failure", func(t *testing.T) {
		reqBody := models.AdminPlayerRequest{SteamID: "123", DisplayName: "Test"}
		body, _ := json.Marshal(reqBody)

		// Имитируем ошибку базы данных
		mockRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error")).Once()

		req, _ := http.NewRequest("POST", "/admin/players", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.AddPlayer(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})
}

func TestAdminHandler_SubmitMatch(t *testing.T) {
	mockService := new(mockLadderService)
	mockRepo := new(mockPlayerRepo)
	h := NewAdminHandler(mockService, mockRepo)

	t.Run("success", func(t *testing.T) {
		reqBody := models.AdminMatchRequest{
			Player1SteamID: "p1",
			Player2SteamID: "p2",
			WinnerSteamID:  "p1",
		}
		body, _ := json.Marshal(reqBody)

		match := &models.Match{ID: 1, Player1SteamID: "p1", Player2SteamID: "p2"}
		// Ожидаем вызов сервиса обработки матча
		mockService.On("ProcessMatch", mock.Anything, "p1", "p2", "p1", mock.Anything, mock.Anything).
			Return(match, nil).Once()

		req, _ := http.NewRequest("POST", "/admin/matches", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.SubmitMatch(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		mockService.AssertExpectations(t)
	})
}

func TestAdminHandler_ResetPlayer(t *testing.T) {
	mockService := new(mockLadderService)
	mockRepo := new(mockPlayerRepo)
	h := NewAdminHandler(mockService, mockRepo)

	t.Run("success", func(t *testing.T) {
		steamID := "123"
		mockRepo.On("ResetRating", mock.Anything, steamID).Return(nil).Once()

		req, _ := http.NewRequest("POST", "/admin/players/"+steamID+"/reset", nil)
		// Для chi.URLParam нужно подсунуть контекст с параметрами
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("steamId", steamID)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.ResetPlayer(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockRepo.AssertExpectations(t)
	})
}

func TestAdminHandler_DeletePlayer(t *testing.T) {
	mockService := new(mockLadderService)
	mockRepo := new(mockPlayerRepo)
	h := NewAdminHandler(mockService, mockRepo)

	t.Run("success", func(t *testing.T) {
		steamID := "123"
		mockRepo.On("Delete", mock.Anything, steamID).Return(nil).Once()

		req, _ := http.NewRequest("DELETE", "/admin/players/"+steamID, nil)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("steamId", steamID)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.DeletePlayer(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockRepo.AssertExpectations(t)
	})
}
