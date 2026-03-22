export interface Player {
  steam_id: string;
  display_name: string;
  avatar_url: string;
  rating: number;
  rd: number;
  volatility: number;
  danisen_rank: number;
  wins: number;
  losses: number;
  created_at: string;
  last_updated: string;
}

export interface Match {
  id: number;
  player1_steam_id: string;
  player2_steam_id: string;
  winner_steam_id: string;
  player1_character: string;
  player2_character: string;
  player1_rating_before: number;
  player2_rating_before: number;
  player1_rating_after: number;
  player2_rating_after: number;
  player1_name: string;
  player2_name: string;
  player1_avatar: string;
  player2_avatar: string;
  created_at: string;
}

export interface LeaderboardResponse {
  players: Player[];
  total: number;
}

export interface MatchesResponse {
  matches: Match[];
}

export interface StatsResponse {
  total_players: number;
  total_matches: number;
}
