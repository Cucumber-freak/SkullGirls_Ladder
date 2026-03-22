CREATE TABLE IF NOT EXISTS players (
    steam_id       TEXT PRIMARY KEY,
    display_name   TEXT NOT NULL,
    avatar_url     TEXT NOT NULL DEFAULT '',
    rating         DOUBLE PRECISION NOT NULL DEFAULT 1500.0,
    rd             DOUBLE PRECISION NOT NULL DEFAULT 350.0,
    volatility     DOUBLE PRECISION NOT NULL DEFAULT 0.06,
    danisen_rank   INTEGER NOT NULL DEFAULT 6,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_updated   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_players_danisen_rank ON players(danisen_rank);
CREATE INDEX idx_players_rating ON players(rating DESC);

CREATE TABLE IF NOT EXISTS matches (
    id                    BIGSERIAL PRIMARY KEY,
    player1_steam_id      TEXT NOT NULL REFERENCES players(steam_id),
    player2_steam_id      TEXT NOT NULL REFERENCES players(steam_id),
    winner_steam_id       TEXT NOT NULL,
    player1_rating_before DOUBLE PRECISION NOT NULL,
    player2_rating_before DOUBLE PRECISION NOT NULL,
    player1_rating_after  DOUBLE PRECISION NOT NULL,
    player2_rating_after  DOUBLE PRECISION NOT NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_winner CHECK (winner_steam_id IN (player1_steam_id, player2_steam_id))
);

CREATE INDEX idx_matches_player1 ON matches(player1_steam_id);
CREATE INDEX idx_matches_player2 ON matches(player2_steam_id);
CREATE INDEX idx_matches_created_at ON matches(created_at DESC);
