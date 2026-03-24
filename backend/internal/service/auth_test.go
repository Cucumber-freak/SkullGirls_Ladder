package service

import (
	"context"
	"testing"

	"github.com/dogwelder/go-glicko-ladder/internal/models"
)

func TestAuthService_JWT(t *testing.T) {
	secret := "test-secret"
	svc := NewAuthService(nil, secret, "", "http://localhost:8080")

	steamID := "76561198000000000"

	token, err := svc.GenerateJWT(steamID)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	validatedID, err := svc.ValidateJWT(token)
	if err != nil {
		t.Fatalf("failed to validate JWT: %v", err)
	}

	if validatedID != steamID {
		t.Errorf("expected steam ID %s, got %s", steamID, validatedID)
	}
}

func TestAuthService_GetOrCreatePlayer(t *testing.T) {
	ctx := context.Background()
	steamID := "76561198000000000"

	t.Run("player already exists", func(t *testing.T) {
		existingPlayer := &models.Player{SteamID: steamID, DisplayName: "Existing"}
		playerRepo := &mockPlayerRepo{
			getByID: func(ctx context.Context, id string) (*models.Player, error) {
				if id == steamID {
					return existingPlayer, nil
				}
				return nil, nil
			},
		}

		svc := NewAuthService(playerRepo, "secret", "", "http://localhost")
		p, err := svc.GetOrCreatePlayer(ctx, steamID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if p.DisplayName != "Existing" {
			t.Errorf("expected existing player, got %v", p)
		}
	})

	// Note: testing the case where the player is NOT found would involve 
	// mocking the Steam API, which requires refactoring AuthService to use
	// an interface for the HTTP client. For now, we test the existing player path.
}
