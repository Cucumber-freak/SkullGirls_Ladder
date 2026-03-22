package models

import "time"

type Player struct {
	SteamID     string    `json:"steam_id"`
	DisplayName string    `json:"display_name"`
	AvatarURL   string    `json:"avatar_url"`
	Rating      float64   `json:"rating"`
	RD          float64   `json:"rd"`
	Volatility  float64   `json:"volatility"`
	DanisenRank int       `json:"danisen_rank"`
	Wins        int       `json:"wins"`
	Losses      int       `json:"losses"`
	CreatedAt   time.Time `json:"created_at"`
	LastUpdated time.Time `json:"last_updated"`
}
