package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
)

// Mock definitions for repositories

type mockPlayerRepo struct {
	getByID        func(ctx context.Context, steamID string) (*models.Player, error)
	create         func(ctx context.Context, player *models.Player) error
	update         func(ctx context.Context, player *models.Player) error
	getLeaderboard func(ctx context.Context, limit, offset int) ([]models.Player, error)
	count          func(ctx context.Context) (int64, error)
	delete         func(ctx context.Context, steamID string) error
	resetRating    func(ctx context.Context, steamID string) error
}

func (m *mockPlayerRepo) GetByID(ctx context.Context, steamID string) (*models.Player, error) {
	return m.getByID(ctx, steamID)
}
func (m *mockPlayerRepo) Create(ctx context.Context, player *models.Player) error {
	return m.create(ctx, player)
}
func (m *mockPlayerRepo) Update(ctx context.Context, player *models.Player) error {
	return m.update(ctx, player)
}
func (m *mockPlayerRepo) GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, error) {
	return m.getLeaderboard(ctx, limit, offset)
}
func (m *mockPlayerRepo) Count(ctx context.Context) (int64, error) {
	return m.count(ctx)
}
func (m *mockPlayerRepo) Delete(ctx context.Context, steamID string) error {
	return m.delete(ctx, steamID)
}
func (m *mockPlayerRepo) ResetRating(ctx context.Context, steamID string) error {
	return m.resetRating(ctx, steamID)
}

type mockMatchRepo struct {
	create      func(ctx context.Context, m *models.Match) error
	getByPlayer func(ctx context.Context, steamID string, limit int) ([]models.Match, error)
	getRecent   func(ctx context.Context, limit int) ([]models.Match, error)
	count       func(ctx context.Context) (int64, error)
}

func (m *mockMatchRepo) Create(ctx context.Context, match *models.Match) error {
	return m.create(ctx, match)
}
func (m *mockMatchRepo) GetByPlayer(ctx context.Context, steamID string, limit int) ([]models.Match, error) {
	return m.getByPlayer(ctx, steamID, limit)
}
func (m *mockMatchRepo) GetRecent(ctx context.Context, limit int) ([]models.Match, error) {
	return m.getRecent(ctx, limit)
}
func (m *mockMatchRepo) Count(ctx context.Context) (int64, error) {
	return m.count(ctx)
}

func TestLadderService_ProcessMatch(t *testing.T) {
	ctx := context.Background()

	t.Run("successful match processing", func(t *testing.T) {
		p1 := &models.Player{SteamID: "p1", Rating: 1500, RD: 350, Volatility: 0.06}
		p2 := &models.Player{SteamID: "p2", Rating: 1500, RD: 350, Volatility: 0.06}

		playerRepo := &mockPlayerRepo{
			getByID: func(ctx context.Context, steamID string) (*models.Player, error) {
				if steamID == "p1" {
					return p1, nil
				}
				if steamID == "p2" {
					return p2, nil
				}
				return nil, nil
			},
			update: func(ctx context.Context, player *models.Player) error {
				return nil
			},
		}

		matchRepo := &mockMatchRepo{
			create: func(ctx context.Context, m *models.Match) error {
				m.ID = 1
				return nil
			},
		}

		svc := NewLadderService(playerRepo, matchRepo)

		match, err := svc.ProcessMatch(ctx, "p1", "p2", "p1", "filia", "cerebella")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if match.WinnerSteamID != "p1" {
			t.Errorf("expected winner p1, got %s", match.WinnerSteamID)
		}

		if p1.Rating <= 1500 {
			t.Errorf("winner rating should increase, got %f", p1.Rating)
		}
		if p2.Rating >= 1500 {
			t.Errorf("loser rating should decrease, got %f", p2.Rating)
		}
	})

	t.Run("cannot play against yourself", func(t *testing.T) {
		svc := NewLadderService(&mockPlayerRepo{}, &mockMatchRepo{})
		_, err := svc.ProcessMatch(ctx, "p1", "p1", "p1", "filia", "filia")
		if err == nil || err.Error() != "cannot play against yourself" {
			t.Errorf("expected 'cannot play against yourself' error, got %v", err)
		}
	})

	t.Run("player not found", func(t *testing.T) {
		playerRepo := &mockPlayerRepo{
			getByID: func(ctx context.Context, steamID string) (*models.Player, error) {
				return nil, nil
			},
		}
		svc := NewLadderService(playerRepo, &mockMatchRepo{})
		_, err := svc.ProcessMatch(ctx, "p1", "p2", "p1", "filia", "cerebella")
		if err == nil || err.Error() != "player 1 not found" {
			t.Errorf("expected 'player 1 not found' error, got %v", err)
		}
	})

	t.Run("db error on get player", func(t *testing.T) {
		playerRepo := &mockPlayerRepo{
			getByID: func(ctx context.Context, steamID string) (*models.Player, error) {
				return nil, errors.New("db error")
			},
		}
		svc := NewLadderService(playerRepo, &mockMatchRepo{})
		_, err := svc.ProcessMatch(ctx, "p1", "p2", "p1", "filia", "cerebella")
		if err == nil || err.Error() != "db error" {
			t.Errorf("expected 'db error', got %v", err)
		}
	})
}
