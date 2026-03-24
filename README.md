# Skullgirls 2nd Encore — Glicko-2 Ranked Ladder

A full-stack web application for tracking player ratings in Skullgirls 2nd Encore. Features a Go-based REST API, a Next.js frontend, and a PostgreSQL database. Ratings are calculated using the **Glicko-2** system, with **Danisen ranks** (1st Dan – 15th Dan) displayed on top.

---

## Features

- **Glicko-2 Rating System**: Accurate skill estimation with rating, deviation (RD), and volatility.
- **Danisen Ranking**: Visual progression system based on rating thresholds.
- **Steam Integration**: Secure authentication via Steam OpenID and automatic profile synchronization (name/avatar).
- **Interactive Search**: Real-time player search by display name or SteamID in the navigation bar.
- **Dynamic Animations**: Smooth UI transitions and stagger effects powered by Framer Motion.
- **Detailed Profiles**: Player statistics, rating history visualization (via Recharts), and match history.
- **Admin Tools**: Built-in management for manually adding players, submitting matches, or resetting ratings.
- **Dockerized**: Easy deployment with Docker and Docker Compose.
- **Robust Testing**: Comprehensive unit tests for handlers, services, and the Glicko-2 algorithm.

---

## Architecture

```
┌─────────────┐       ┌──────────────┐       ┌────────────┐
│  Next.js    │──API──│  Go Backend  │──SQL──│ PostgreSQL │
│  :3000      │       │  :8080       │       │  :5432     │
└─────────────┘       └──────────────┘       └────────────┘
                             │
                       Steam OpenID
```

- **Frontend**: Next.js 15 (App Router), Tailwind CSS 4, Framer Motion, TanStack Query. Communicates with the backend via HTTP with httpOnly cookies for auth.
- **Backend**: Go (Golang), Chi router, pgx driver, golang-migrate. Provides a JSON REST API and handles rating calculations.
- **Database**: PostgreSQL 16. Stores players and match history.

---

## Project Structure

```
go-glicko-ladder/
├── backend/
│   ├── cmd/server/main.go           # Entry point: dependency injection & HTTP server
│   ├── internal/
│   │   ├── config/                  # Environment configuration
│   │   ├── database/                # DB connection & embedded SQL migrations
│   │   ├── glicko2/                 # Glicko-2 algorithm implementation & unit tests
│   │   ├── danisen/                 # Rating to Danisen rank mapping
│   │   ├── models/                  # Struct definitions & JSON tags
│   │   ├── repository/              # SQL queries (Player & Match repos)
│   │   ├── service/                 # Business logic (Ladder & Auth services)
│   │   ├── handler/                 # HTTP handlers & unit tests (Admin, Auth, Match, Player)
│   │   └── middleware/              # JWT & Admin protection middlewares
├── frontend/
│   ├── src/
│   │   ├── app/                     # Next.js pages & layouts
│   │   ├── components/              # Shared UI components (Navbar, Badge, etc.)
│   │   └── lib/                     # API client, types, and utilities
├── docker-compose.yml               # Orchestration for the whole stack
└── README.md
```

---

## API Endpoints

### Public
| Method | Path | Description |
|-------|------|----------|
| GET | `/api/players` | Leaderboard (paginated) |
| GET | `/api/players/search?q=...` | Real-time player search |
| GET | `/api/players/:steamId` | Detailed player profile |
| GET | `/api/players/:steamId/matches` | Player's match history |
| GET | `/api/stats` | Global ladder statistics |
| GET | `/api/matches/recent` | Most recent matches |

### Authentication
| Method | Path | Description |
|-------|------|----------|
| GET | `/api/auth/steam` | Redirect to Steam OpenID |
| GET | `/api/auth/steam/callback` | Steam callback handler (sets JWT cookie) |
| POST | `/api/auth/logout` | Clear auth cookie |
| GET | `/api/auth/me` | Current logged-in player |

### Authenticated & Admin
| Method | Path | Description |
|-------|------|----------|
| POST | `/api/matches` | Report match result (requires login) |
| POST | `/api/admin/players` | Manually add player (admin only) |
| POST | `/api/admin/matches` | Submit match result (admin only) |
| DELETE | `/api/admin/players/:steamId` | Remove player (admin only) |

---

## Getting Started

### Prerequisites
- Go 1.21+
- Node.js 22+
- Docker & Docker Compose

### Fast Track (Docker)
1. Copy `.env.example` to `.env`.
2. Provide your `STEAM_API_KEY` (Get one [here](https://steamcommunity.com/dev/apikey)).
3. Run:
   ```bash
   docker-compose up --build
   ```

### Local Development
**Backend:**
```bash
cd backend
cp .env.example .env # Fill in your keys
go run ./cmd/server
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

---

## Rating & Ranking

### Glicko-2 System
The system tracks three parameters for each player:
- **Rating**: Estimated skill level (Default: 1500).
- **RD (Rating Deviation)**: Uncertainty of the rating (Default: 350).
- **Volatility**: Consistency of performance (Default: 0.06).

### Danisen Ranks
Visual ranks are mapped from ratings in increments of 100:
- **1st - 3rd Dan**: Beginner (1000 - 1299)
- **4th - 6th Dan**: Intermediate (1300 - 1599)
- **7th - 9th Dan**: Advanced (1600 - 1899)
- **10th - 12th Dan**: Expert (1900 - 2199)
- **13th - 15th Dan**: Master (2200+)

---

## Development & Testing
The project maintains high code quality with extensive testing:
- **Backend Tests**: Run `go test ./internal/...` inside the `backend` folder.
- **Frontend Linting**: Run `npm run lint` inside the `frontend` folder.

---

## Roadmap
- [x] Player Search
- [x] Animation System
- [x] Unit Tests for Handlers
- [ ] Rating History Charts
- [ ] Mobile-optimized Navigation
- [ ] Rate Limiting for API protection
- [ ] Match confirmation system
