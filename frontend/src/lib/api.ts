import type {
  Player,
  Match,
  LeaderboardResponse,
  MatchesResponse,
  StatsResponse,
} from "./types";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

async function fetchAPI<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || res.statusText);
  }
  return res.json();
}

export const api = {
  getLeaderboard: (limit = 50, offset = 0) =>
    fetchAPI<LeaderboardResponse>(
      `/api/players?limit=${limit}&offset=${offset}`,
    ),

  getPlayer: (steamId: string) =>
    fetchAPI<Player>(`/api/players/${steamId}`),

  getPlayerMatches: (steamId: string, limit = 10) =>
    fetchAPI<MatchesResponse>(
      `/api/players/${steamId}/matches?limit=${limit}`,
    ),

  getStats: () => fetchAPI<StatsResponse>(`/api/stats`),

  getRecentMatches: (limit = 20) =>
    fetchAPI<MatchesResponse>(`/api/matches/recent?limit=${limit}`),

  searchPlayers: (query: string) =>
    fetchAPI<Player[]>(`/api/players/search?q=${encodeURIComponent(query)}`),

  getMe: () => fetchAPI<Player>(`/api/auth/me`),

  logout: () =>
    fetchAPI<{ message: string }>(`/api/auth/logout`, { method: "POST" }),

  getSteamLoginURL: () => `${API_URL}/api/auth/steam`,

  // Admin
  adminAddPlayer: (steamId: string, displayName: string) =>
    fetchAPI<Player>(`/api/admin/players`, {
      method: "POST",
      body: JSON.stringify({
        steam_id: steamId,
        display_name: displayName,
      }),
    }),

  adminSubmitMatch: (p1: string, p2: string, winner: string, p1Char: string, p2Char: string) =>
    fetchAPI<Match>(`/api/admin/matches`, {
      method: "POST",
      body: JSON.stringify({
        player1_steam_id: p1,
        player2_steam_id: p2,
        winner_steam_id: winner,
        player1_character: p1Char,
        player2_character: p2Char,
      }),
    }),

  adminResetPlayer: (steamId: string) =>
    fetchAPI<void>(`/api/admin/reset/${steamId}`, { method: "POST" }),

  adminDeletePlayer: (steamId: string) =>
    fetchAPI<void>(`/api/admin/players/${steamId}`, { method: "DELETE" }),
};
