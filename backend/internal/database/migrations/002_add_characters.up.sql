ALTER TABLE matches
ADD COLUMN player1_character TEXT NOT NULL DEFAULT 'unknown',
ADD COLUMN player2_character TEXT NOT NULL DEFAULT 'unknown';
