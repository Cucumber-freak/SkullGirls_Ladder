package service

import (
	"context"
	"net/http"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
)

type LadderService interface {
	ProcessMatch(ctx context.Context, p1SteamID, p2SteamID, winnerSteamID, p1Char, p2Char string) (*models.Match, error)
	GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, int64, error)
	GetPlayer(ctx context.Context, steamID string) (*models.Player, error)
	GetPlayerMatches(ctx context.Context, steamID string, limit int) ([]models.Match, error)
	GetRecentMatches(ctx context.Context, limit int) ([]models.Match, error)
	GetStats(ctx context.Context) (map[string]interface{}, error)
	SearchPlayers(ctx context.Context, query string) ([]models.Player, error)
}

type AuthService interface {
	GetSteamLoginURL() string
	ValidateCallback(r *http.Request) (string, error)
	GetOrCreatePlayer(ctx context.Context, steamID string) (*models.Player, error)
	GenerateJWT(steamID string) (string, error)
	ValidateJWT(tokenStr string) (string, error)
}
