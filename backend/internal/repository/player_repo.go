package repository

import (
	"context"
	"errors"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlayerRepo struct {
	pool *pgxpool.Pool
}

func NewPlayerRepo(pool *pgxpool.Pool) *PlayerRepo {
	return &PlayerRepo{pool: pool}
}

// scanPlayer maps all 9 columns from a single row into a Player.
func scanPlayer(row pgx.Row) (*models.Player, error) {
	var p models.Player
	err := row.Scan(
		&p.SteamID,
		&p.DisplayName,
		&p.AvatarURL,
		&p.Rating,
		&p.RD,
		&p.Volatility,
		&p.DanisenRank,
		&p.CreatedAt,
		&p.LastUpdated,
		&p.Wins,
		&p.Losses,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlayerRepo) GetByID(ctx context.Context, steamID string) (*models.Player, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT p.steam_id, p.display_name, p.avatar_url, p.rating, p.rd, p.volatility, p.danisen_rank, p.created_at, p.last_updated,
		 (SELECT COUNT(*) FROM matches WHERE winner_steam_id = p.steam_id) as wins,
		 (SELECT COUNT(*) FROM matches WHERE (player1_steam_id = p.steam_id OR player2_steam_id = p.steam_id) AND winner_steam_id != p.steam_id) as losses
		 FROM players p WHERE p.steam_id = $1`, steamID)
	p, err := scanPlayer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *PlayerRepo) Create(ctx context.Context, player *models.Player) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO players (steam_id, display_name, avatar_url, rating, rd, volatility, danisen_rank, created_at, last_updated)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())`,
		player.SteamID, player.DisplayName, player.AvatarURL,
		player.Rating, player.RD, player.Volatility, player.DanisenRank)
	return err
}

func (r *PlayerRepo) Update(ctx context.Context, player *models.Player) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE players SET rating = $1, rd = $2, volatility = $3, danisen_rank = $4, last_updated = NOW()
		 WHERE steam_id = $5`,
		player.Rating, player.RD, player.Volatility, player.DanisenRank, player.SteamID)
	return err
}

func (r *PlayerRepo) GetLeaderboard(ctx context.Context, limit, offset int) ([]models.Player, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.steam_id, p.display_name, p.avatar_url, p.rating, p.rd, p.volatility, p.danisen_rank, p.created_at, p.last_updated,
		 (SELECT COUNT(*) FROM matches WHERE winner_steam_id = p.steam_id) as wins,
		 (SELECT COUNT(*) FROM matches WHERE (player1_steam_id = p.steam_id OR player2_steam_id = p.steam_id) AND winner_steam_id != p.steam_id) as losses
		 FROM players p ORDER BY p.rating DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	players := []models.Player{}
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		players = append(players, *p)
	}
	return players, rows.Err()
}

func (r *PlayerRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM players`).Scan(&count)
	return count, err
}

func (r *PlayerRepo) Delete(ctx context.Context, steamID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM players WHERE steam_id = $1`, steamID)
	return err
}

func (r *PlayerRepo) ResetRating(ctx context.Context, steamID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE players SET rating = 1500, rd = 350, volatility = 0.06, danisen_rank = 6, last_updated = NOW()
		 WHERE steam_id = $1`, steamID)
	return err
}

func (r *PlayerRepo) Search(ctx context.Context, query string, limit int) ([]models.Player, error) {
	// Search by display_name (case-insensitive) or steam_id
	searchQuery := "%" + query + "%"
	rows, err := r.pool.Query(ctx,
		`SELECT p.steam_id, p.display_name, p.avatar_url, p.rating, p.rd, p.volatility, p.danisen_rank, p.created_at, p.last_updated,
		 (SELECT COUNT(*) FROM matches WHERE winner_steam_id = p.steam_id) as wins,
		 (SELECT COUNT(*) FROM matches WHERE (player1_steam_id = p.steam_id OR player2_steam_id = p.steam_id) AND winner_steam_id != p.steam_id) as losses
		 FROM players p 
		 WHERE p.display_name ILIKE $1 OR p.steam_id ILIKE $1
		 ORDER BY p.rating DESC 
		 LIMIT $2`, searchQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	players := []models.Player{}
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		players = append(players, *p)
	}
	return players, rows.Err()
}
