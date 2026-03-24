package repository

import (
	"context"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
)

type PlayerRepository interface {
	GetByID(ctx context.Context, steamID string) (*models.Player, error)
	Create(ctx context.Context, player *models.Player) error
	Update(ctx context.Context, player *models.Player) error
	GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, error)
	Count(ctx context.Context) (int64, error)
	Delete(ctx context.Context, steamID string) error
	ResetRating(ctx context.Context, steamID string) error
	Search(ctx context.Context, query string, limit int) ([]models.Player, error)
}

type MatchRepository interface {
	Create(ctx context.Context, m *models.Match) error
	GetByPlayer(ctx context.Context, steamID string, limit int) ([]models.Match, error)
	GetRecent(ctx context.Context, limit int) ([]models.Match, error)
	Count(ctx context.Context) (int64, error)
}
