package main

import (
	"log"
	"net/http"

	"github.com/dogwelder/go-glicko-ladder/internal/config"
	"github.com/dogwelder/go-glicko-ladder/internal/database"
	"github.com/dogwelder/go-glicko-ladder/internal/handler"
	"github.com/dogwelder/go-glicko-ladder/internal/middleware"
	"github.com/dogwelder/go-glicko-ladder/internal/repository"
	"github.com/dogwelder/go-glicko-ladder/internal/service"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := database.RunMigrations(cfg.DatabaseURL); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	playerRepo := repository.NewPlayerRepo(pool)
	matchRepo := repository.NewMatchRepo(pool)

	ladderSvc := service.NewLadderService(playerRepo, matchRepo)
	authSvc := service.NewAuthService(playerRepo, cfg.JWTSecret, cfg.SteamAPIKey, cfg.BaseURL)

	playerH := handler.NewPlayerHandler(ladderSvc)
	matchH := handler.NewMatchHandler(ladderSvc)
	authH := handler.NewAuthHandler(authSvc, cfg.FrontendURL)
	adminH := handler.NewAdminHandler(ladderSvc, playerRepo)

	r := chi.NewRouter()

	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.FrontendURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Public routes
	r.Get("/api/players", playerH.GetLeaderboard)
	r.Get("/api/players/search", playerH.SearchPlayers)
	r.Get("/api/players/{steamId}", playerH.GetPlayer)
	r.Get("/api/players/{steamId}/matches", playerH.GetPlayerMatches)
	r.Get("/api/stats", playerH.GetStats)
	r.Get("/api/matches/recent", matchH.GetRecentMatches)

	// Auth routes
	r.Get("/api/auth/steam", authH.SteamLogin)
	r.Get("/api/auth/steam/callback", authH.SteamCallback)
	r.Post("/api/auth/logout", authH.Logout)

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(authSvc))
		r.Get("/api/auth/me", authH.Me)
		r.Post("/api/matches", matchH.ReportMatch)
	})

	// Admin routes (dev-only)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAdmin(cfg.EnableAdmin))
		r.Post("/api/admin/players", adminH.AddPlayer)
		r.Post("/api/admin/matches", adminH.SubmitMatch)
		r.Post("/api/admin/reset/{steamId}", adminH.ResetPlayer)
		r.Delete("/api/admin/players/{steamId}", adminH.DeletePlayer)
	})

	log.Printf("Server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
