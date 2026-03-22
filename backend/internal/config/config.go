package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
	JWTSecret   string
	SteamAPIKey string
	FrontendURL string
	EnableAdmin bool
	BaseURL     string
}

// Load reads config from environment, optionally loading a .env file first.
// Returns an error if any required field is missing.
func Load() (*Config, error) {
	// Ignore error: .env is optional (not present in production)
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        envOr("PORT", "8080"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		SteamAPIKey: os.Getenv("STEAM_API_KEY"),
		FrontendURL: envOr("FRONTEND_URL", "http://localhost:3000"),
		EnableAdmin: os.Getenv("ENABLE_ADMIN") == "true",
		BaseURL:     envOr("BASE_URL", "http://localhost:8080"),
	}

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if cfg.SteamAPIKey == "" {
		missing = append(missing, "STEAM_API_KEY")
	}
	if len(missing) > 0 {
		return nil, errors.New("missing required env vars: " + join(missing))
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// join concatenates strings with ", " separator without importing strings package.
func join(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
