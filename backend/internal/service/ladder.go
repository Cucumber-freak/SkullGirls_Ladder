package service

import (
	"context"
	"errors"

	"github.com/dogwelder/go-glicko-ladder/internal/danisen"
	"github.com/dogwelder/go-glicko-ladder/internal/glicko2"
	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/dogwelder/go-glicko-ladder/internal/repository"
)

// LadderService orchestrates match processing, rating updates, and queries.
type ladderService struct {
	players repository.PlayerRepository
	matches repository.MatchRepository
}

func NewLadderService(players repository.PlayerRepository, matches repository.MatchRepository) LadderService {
	return &ladderService{players: players, matches: matches}
}

// ProcessMatch validates players, computes Glicko-2 updates, and stores the result.
func (s *ladderService) ProcessMatch(ctx context.Context, p1SteamID, p2SteamID, winnerSteamID, p1Char, p2Char string) (*models.Match, error) {
	if p1SteamID == p2SteamID {
		return nil, errors.New("cannot play against yourself")
	}

	p1, err := s.players.GetByID(ctx, p1SteamID)
	if err != nil {
		return nil, err
	}
	if p1 == nil {
		return nil, errors.New("player 1 not found")
	}

	p2, err := s.players.GetByID(ctx, p2SteamID)
	if err != nil {
		return nil, err
	}
	if p2 == nil {
		return nil, errors.New("player 2 not found")
	}

	// Determine score from p1's perspective
	var score float64
	switch winnerSteamID {
	case p1SteamID:
		score = 1.0
	case p2SteamID:
		score = 0.0
	default:
		return nil, errors.New("winner must be one of the two players")
	}

	g1 := glicko2.Player{Rating: p1.Rating, RD: p1.RD, Volatility: p1.Volatility}
	g2 := glicko2.Player{Rating: p2.Rating, RD: p2.RD, Volatility: p2.Volatility}

	new1, new2 := glicko2.UpdateSingle(g1, g2, score)

	m := &models.Match{
		Player1SteamID:      p1SteamID,
		Player2SteamID:      p2SteamID,
		WinnerSteamID:       winnerSteamID,
		Player1Character:    p1Char,
		Player2Character:    p2Char,
		Player1RatingBefore: p1.Rating,
		Player2RatingBefore: p2.Rating,
		Player1RatingAfter:  new1.Rating,
		Player2RatingAfter:  new2.Rating,
	}

	if err := s.matches.Create(ctx, m); err != nil {
		return nil, err
	}


	p1.Rating = new1.Rating
	p1.RD = new1.RD
	p1.Volatility = new1.Volatility
	p1.DanisenRank = danisen.RankFromRating(new1.Rating)
	if err := s.players.Update(ctx, p1); err != nil {
		return nil, err
	}

	p2.Rating = new2.Rating
	p2.RD = new2.RD
	p2.Volatility = new2.Volatility
	p2.DanisenRank = danisen.RankFromRating(new2.Rating)
	if err := s.players.Update(ctx, p2); err != nil {
		return nil, err
	}

	return m, nil
}

// GetLeaderboard returns a page of players sorted by rating and the total count.
func (s *ladderService) GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, int64, error) {
	players, err := s.players.GetLeaderboard(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.players.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	return players, total, nil
}

// GetPlayer returns a single player by Steam ID.
func (s *ladderService) GetPlayer(ctx context.Context, steamID string) (*models.Player, error) {
	return s.players.GetByID(ctx, steamID)
}

// GetPlayerMatches returns recent matches for a player.
func (s *ladderService) GetPlayerMatches(ctx context.Context, steamID string, limit int) ([]models.Match, error) {
	return s.matches.GetByPlayer(ctx, steamID, limit)
}

// GetRecentMatches returns the most recent matches across all players.
func (s *ladderService) GetRecentMatches(ctx context.Context, limit int) ([]models.Match, error) {
	return s.matches.GetRecent(ctx, limit)
}

// GetStats returns aggregate ladder statistics.
func (s *ladderService) GetStats(ctx context.Context) (map[string]interface{}, error) {
	playerCount, err := s.players.Count(ctx)
	if err != nil {
		return nil, err
	}

	matchCount, err := s.matches.Count(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_players": playerCount,
		"total_matches": matchCount,
	}, nil
}

func (s *ladderService) SearchPlayers(ctx context.Context, query string) ([]models.Player, error) {
	if query == "" {
		return []models.Player{}, nil
	}
	return s.players.Search(ctx, query, 10)
}

