package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/dogwelder/go-glicko-ladder/internal/glicko2"
	"github.com/dogwelder/go-glicko-ladder/internal/models"
	"github.com/dogwelder/go-glicko-ladder/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	openid "github.com/yohcop/openid-go"
)

// AuthService handles Steam OpenID authentication and JWT token management.
type authService struct {
	players        repository.PlayerRepository
	jwtSecret      []byte
	steamAPIKey    string
	baseURL        string
	nonceStore     openid.NonceStore
	discoveryCache openid.DiscoveryCache
}

func NewAuthService(players repository.PlayerRepository, jwtSecret, steamAPIKey, baseURL string) AuthService {
	return &authService{
		players:        players,
		jwtSecret:      []byte(jwtSecret),
		steamAPIKey:    steamAPIKey,
		baseURL:        baseURL,
		nonceStore:     openid.NewSimpleNonceStore(),
		discoveryCache: openid.NewSimpleDiscoveryCache(),
	}
}

// GetSteamLoginURL returns the Steam OpenID redirect URL.
func (s *authService) GetSteamLoginURL() string {
	callbackURL := s.baseURL + "/api/auth/steam/callback"
	url, _ := openid.RedirectURL(
		"https://steamcommunity.com/openid",
		callbackURL,
		s.baseURL,
	)
	return url
}

// ValidateCallback verifies the Steam OpenID response and extracts the Steam ID.
func (s *authService) ValidateCallback(r *http.Request) (string, error) {
	fullURL := s.baseURL + r.RequestURI
	id, err := openid.Verify(fullURL, s.discoveryCache, s.nonceStore)
	if err != nil {
		return "", fmt.Errorf("openid verification failed: %w", err)
	}

	// Extract Steam ID from the claimed ID URL
	// Format: https://steamcommunity.com/openid/id/<steamid>
	const prefix = "https://steamcommunity.com/openid/id/"
	if len(id) <= len(prefix) {
		return "", errors.New("invalid steam openid response")
	}
	return id[len(prefix):], nil
}

// GetOrCreatePlayer fetches the player or creates a new one with profile from Steam.
func (s *authService) GetOrCreatePlayer(ctx context.Context, steamID string) (*models.Player, error) {
	p, err := s.players.GetByID(ctx, steamID)
	if err != nil {
		return nil, err
	}
	if p != nil {
		return p, nil
	}

	displayName, avatarURL := s.fetchSteamProfile(steamID)

	p = &models.Player{
		SteamID:     steamID,
		DisplayName: displayName,
		AvatarURL:   avatarURL,
		Rating:      glicko2.DefaultRating,
		RD:          glicko2.DefaultRD,
		Volatility:  glicko2.DefaultVolatility,
		DanisenRank: 6,
	}
	if err := s.players.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// GenerateJWT creates a signed JWT token for the given Steam ID.
func (s *authService) GenerateJWT(steamID string) (string, error) {
	claims := jwt.MapClaims{
		"steam_id": steamID,
		"exp":      time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// ValidateJWT parses and validates a JWT, returning the Steam ID.
func (s *authService) ValidateJWT(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token")
	}

	steamID, ok := claims["steam_id"].(string)
	if !ok {
		return "", errors.New("steam_id not found in token")
	}
	return steamID, nil
}

// fetchSteamProfile calls the Steam Web API to get a player's display name and avatar.
// Falls back to steamID as display name on any error.
func (s *authService) fetchSteamProfile(steamID string) (displayName, avatarURL string) {
	if s.steamAPIKey == "" {
		return steamID, ""
	}

	url := fmt.Sprintf(
		"https://api.steampowered.com/ISteamUser/GetPlayerSummaries/v0002/?key=%s&steamids=%s",
		s.steamAPIKey, steamID,
	)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("steam api request failed for %s: %v", steamID, err)
		return steamID, ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("steam api read failed for %s: %v", steamID, err)
		return steamID, ""
	}

	var result struct {
		Response struct {
			Players []struct {
				PersonaName string `json:"personaname"`
				AvatarFull  string `json:"avatarfull"`
			} `json:"players"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("steam api parse failed for %s: %v", steamID, err)
		return steamID, ""
	}

	if len(result.Response.Players) == 0 {
		log.Printf("steam api returned no players for %s", steamID)
		return steamID, ""
	}

	p := result.Response.Players[0]
	name := p.PersonaName
	if name == "" {
		name = steamID
	}
	return name, p.AvatarFull
}