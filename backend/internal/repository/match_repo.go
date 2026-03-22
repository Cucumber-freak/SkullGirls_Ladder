package repository

import (
	"context"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MatchRepo provides database operations for matches.
type MatchRepo struct {
	DB *pgxpool.Pool
}

// NewMatchRepo creates a MatchRepo.
func NewMatchRepo(pool *pgxpool.Pool) *MatchRepo {
	return &MatchRepo{DB: pool}
}

// Create inserts a match and populates its ID and CreatedAt from the database.
func (r *MatchRepo) Create(ctx context.Context, m *models.Match) error {
	return r.DB.QueryRow(ctx,
		`INSERT INTO matches
			(player1_steam_id, player2_steam_id, winner_steam_id,
			 player1_character, player2_character,
			 player1_rating_before, player2_rating_before,
			 player1_rating_after, player2_rating_after)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		 RETURNING id, created_at`,
		m.Player1SteamID, m.Player2SteamID, m.WinnerSteamID,
		m.Player1Character, m.Player2Character,
		m.Player1RatingBefore, m.Player2RatingBefore,
		m.Player1RatingAfter, m.Player2RatingAfter,
	).Scan(&m.ID, &m.CreatedAt)
}

// GetByPlayer returns the most recent matches involving the given player.
func (r *MatchRepo) GetByPlayer(ctx context.Context, steamID string, limit int) ([]models.Match, error) {
	rows, err := r.DB.Query(ctx,
		`SELECT m.id, m.player1_steam_id, m.player2_steam_id, m.winner_steam_id,
				m.player1_character, m.player2_character,
				m.player1_rating_before, m.player2_rating_before,
				m.player1_rating_after, m.player2_rating_after,
				p1.display_name, p2.display_name,
				p1.avatar_url, p2.avatar_url,
				m.created_at
		 FROM matches m
		 JOIN players p1 ON p1.steam_id = m.player1_steam_id
		 JOIN players p2 ON p2.steam_id = m.player2_steam_id
		 WHERE m.player1_steam_id = $1 OR m.player2_steam_id = $1
		 ORDER BY m.created_at DESC
		 LIMIT $2`, steamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectMatches(rows)
}

// GetRecent returns the most recent matches across all players.
func (r *MatchRepo) GetRecent(ctx context.Context, limit int) ([]models.Match, error) {
	rows, err := r.DB.Query(ctx,
		`SELECT m.id, m.player1_steam_id, m.player2_steam_id, m.winner_steam_id,
				m.player1_character, m.player2_character,
				m.player1_rating_before, m.player2_rating_before,
				m.player1_rating_after, m.player2_rating_after,
				p1.display_name, p2.display_name,
				p1.avatar_url, p2.avatar_url,
				m.created_at
		 FROM matches m
		 JOIN players p1 ON p1.steam_id = m.player1_steam_id
		 JOIN players p2 ON p2.steam_id = m.player2_steam_id
		 ORDER BY m.created_at DESC
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectMatches(rows)
}

// Count returns the total number of recorded matches.
func (r *MatchRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.DB.QueryRow(ctx, `SELECT COUNT(*) FROM matches`).Scan(&n)
	return n, err
}

// scanMatch scans a single row from a matches query into a Match.
func scanMatch(rows pgx.Rows) (models.Match, error) {
	var m models.Match
	err := rows.Scan(
		&m.ID,
		&m.Player1SteamID, &m.Player2SteamID, &m.WinnerSteamID,
		&m.Player1Character, &m.Player2Character,
		&m.Player1RatingBefore, &m.Player2RatingBefore,
		&m.Player1RatingAfter, &m.Player2RatingAfter,
		&m.Player1Name, &m.Player2Name,
		&m.Player1Avatar, &m.Player2Avatar,
		&m.CreatedAt,
	)
	return m, err
}

// collectMatches drains rows into a slice using scanMatch.
func collectMatches(rows pgx.Rows) ([]models.Match, error) {
	matches := []models.Match{}
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}
