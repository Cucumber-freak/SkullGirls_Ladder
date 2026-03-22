package models

import "time"

type Match struct {
	ID                  int64     `json:"id"`
	Player1SteamID      string    `json:"player1_steam_id"`
	Player2SteamID      string    `json:"player2_steam_id"`
	WinnerSteamID       string    `json:"winner_steam_id"`
	Player1Character    string    `json:"player1_character"`
	Player2Character    string    `json:"player2_character"`
	Player1RatingBefore float64   `json:"player1_rating_before"`
	Player2RatingBefore float64   `json:"player2_rating_before"`
	Player1RatingAfter  float64   `json:"player1_rating_after"`
	Player2RatingAfter  float64   `json:"player2_rating_after"`
	Player1Name         string    `json:"player1_name"`
	Player2Name         string    `json:"player2_name"`
	Player1Avatar       string    `json:"player1_avatar"`
	Player2Avatar       string    `json:"player2_avatar"`
	CreatedAt           time.Time `json:"created_at"`
}

// MatchRequest is the incoming payload for reporting a match.
type MatchRequest struct {
	OpponentSteamID  string `json:"opponent_steam_id"`
	WinnerSteamID    string `json:"winner_steam_id"`
	PlayerCharacter   string `json:"player_character"`
	OpponentCharacter string `json:"opponent_character"`
}

// AdminMatchRequest allows admin to specify both players.
type AdminMatchRequest struct {
	Player1SteamID   string `json:"player1_steam_id"`
	Player2SteamID   string `json:"player2_steam_id"`
	WinnerSteamID    string `json:"winner_steam_id"`
	Player1Character string `json:"player1_character"`
	Player2Character string `json:"player2_character"`
}

// AdminPlayerRequest for manually adding a player.
type AdminPlayerRequest struct {
	SteamID     string `json:"steam_id"`
	DisplayName string `json:"display_name"`
}
