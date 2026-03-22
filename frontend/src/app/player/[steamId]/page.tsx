"use client";

import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { DanisenBadge } from "@/components/DanisenBadge";
import { getCharacterIcon, getCharacterName } from "@/lib/characters";
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

interface Player {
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

interface Match {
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

async function fetchPlayer(steamId: string): Promise<Player> {
  const res = await fetch(`${API}/api/players/${steamId}`, { credentials: "include" });
  if (!res.ok) throw new Error(`Failed to fetch player: ${res.status}`);
  return res.json();
}

async function fetchMatches(steamId: string): Promise<Match[]> {
  const res = await fetch(`${API}/api/players/${steamId}/matches?limit=100`, {
    credentials: "include",
  });
  if (!res.ok) throw new Error(`Failed to fetch matches: ${res.status}`);
  const data = await res.json();
  return data.matches ?? [];
}

function PlayerAvatar({ player }: { player: Player }) {
  if (player.avatar_url) {
    return (
      <img
        src={player.avatar_url}
        alt={player.display_name}
        className="h-20 w-20 rounded-full border-2 border-purple-500"
      />
    );
  }

  // Fallback: initials
  const initials = player.display_name
    .split(/\s+/)
    .slice(0, 2)
    .map((w) => w[0]?.toUpperCase() ?? "")
    .join("");

  return (
    <div className="flex h-20 w-20 items-center justify-center rounded-full border-2 border-purple-500 bg-purple-900 text-2xl font-bold text-white">
      {initials || "?"}
    </div>
  );
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

function RatingGraph({ matches, steamId, character }: { matches: Match[]; steamId: string; character: string }) {
  const data = matches
    .filter(m => (m.player1_steam_id === steamId && m.player1_character === character) || 
                (m.player2_steam_id === steamId && m.player2_character === character))
    .reverse() // Oldest to newest
    .map((m, i) => ({
      name: i + 1,
      rating: Math.round(m.player1_steam_id === steamId ? m.player1_rating_after : m.player2_rating_after),
    }));

  if (data.length < 2) return null;

  return (
    <div className="mb-8 rounded-xl border border-neutral-800 bg-neutral-900/50 p-6">
      <div className="mb-4 flex items-center gap-3">
        <img src={getCharacterIcon(character)} alt={character} className="h-10 w-10 object-contain" />
        <h3 className="text-lg font-semibold text-purple-300">{getCharacterName(character)} Progress</h3>
      </div>
      <div className="h-64 w-full">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart data={data}>
            <CartesianGrid strokeDasharray="3 3" stroke="#262626" />
            <XAxis dataKey="name" stroke="#737373" fontSize={12} tickLine={false} axisLine={false} />
            <YAxis stroke="#737373" fontSize={12} tickLine={false} axisLine={false} domain={['dataMin - 50', 'dataMax + 50']} />
            <Tooltip
              contentStyle={{ backgroundColor: "#171717", border: "#262626" }}
              itemStyle={{ color: "#a855f7" }}
            />
            <Line
              type="monotone"
              dataKey="rating"
              stroke="#a855f7"
              strokeWidth={2}
              dot={{ r: 4, fill: "#a855f7" }}
              activeDot={{ r: 6 }}
            />
          </LineChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}

export default function PlayerPage() {
  const { steamId } = useParams<{ steamId: string }>();

  const playerQuery = useQuery({
    queryKey: ["player", steamId],
    queryFn: () => fetchPlayer(steamId),
    enabled: !!steamId,
  });

  const matchesQuery = useQuery({
    queryKey: ["player-matches", steamId],
    queryFn: () => fetchMatches(steamId),
    enabled: !!steamId,
  });

  if (playerQuery.isLoading) {
    return (
      <main className="flex min-h-screen items-center justify-center">
        <p className="animate-pulse text-lg text-neutral-400">Loading player…</p>
      </main>
    );
  }

  if (playerQuery.isError || !playerQuery.data) {
    return (
      <main className="flex min-h-screen flex-col items-center justify-center gap-4">
        <p className="text-lg text-red-400">Player not found</p>
        <Link href="/" className="text-purple-400 hover:underline">
          ← Back to leaderboard
        </Link>
      </main>
    );
  }

  const player = playerQuery.data;
  const matches = matchesQuery.data ?? [];

  const totalGames = player.wins + player.losses;
  const winRate = totalGames > 0 ? (player.wins / totalGames) * 100 : 0;

  // Get unique characters played by this player
  const characters = Array.from(new Set(matches.map(m => 
    m.player1_steam_id === steamId ? m.player1_character : m.player2_character
  ))).filter(Boolean);

  return (
    <main className="mx-auto w-full max-w-4xl px-4 py-12">
      {/* Player header */}
      <div className="mb-8 flex items-center gap-6">
        <PlayerAvatar player={player} />
        <div>
          <h1 className="text-3xl font-bold text-white">{player.display_name}</h1>
          <div className="mt-2 flex items-center gap-4">
            <DanisenBadge rating={player.rating} />
            <span className="text-sm text-neutral-400">
              {player.wins}W - {player.losses}L ({winRate.toFixed(1)}%)
            </span>
          </div>
        </div>
      </div>

      {/* Stats card */}
      <div className="mb-10 grid grid-cols-2 gap-4 rounded-xl border border-neutral-800 bg-neutral-900 p-6 sm:grid-cols-4">
        <Stat label="Rating" value={Math.round(player.rating).toString()} />
        <Stat label="Win Rate" value={`${winRate.toFixed(1)}%`} />
        <Stat label="Total Matches" value={totalGames.toString()} />
        <Stat label="Member since" value={formatDate(player.created_at)} />
      </div>

      {/* Character Graphs */}
      {characters.length > 0 && (
        <div className="mb-12">
          <h2 className="mb-6 text-xl font-semibold text-white">Rating History by Character</h2>
          {characters.map(char => (
            <RatingGraph key={char} matches={matches} steamId={steamId} character={char} />
          ))}
        </div>
      )}

      {/* Match history */}
      <h2 className="mb-4 text-xl font-semibold text-white">Recent Matches</h2>

      {matchesQuery.isLoading ? (
        <p className="animate-pulse text-neutral-400">Loading matches…</p>
      ) : matches.length === 0 ? (
        <p className="text-neutral-500">No matches recorded yet.</p>
      ) : (
        <div className="overflow-x-auto rounded-xl border border-neutral-800">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-neutral-800 bg-neutral-900 text-neutral-400">
              <tr>
                <th className="px-4 py-3">Opponent</th>
                <th className="px-4 py-3">Result</th>
                <th className="px-4 py-3">Characters</th>
                <th className="px-4 py-3">Rating Change</th>
                <th className="px-4 py-3">Date</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-neutral-800">
              {matches.map((m) => (
                <MatchRow key={m.id} match={m} steamId={steamId} />
              ))}
            </tbody>
          </table>
        </div>
      )}
    </main>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs uppercase tracking-wider text-neutral-500">{label}</p>
      <p className="mt-1 text-lg font-semibold text-white">{value}</p>
    </div>
  );
}

function MatchRow({ match, steamId }: { match: Match; steamId: string }) {
  const isPlayer1 = match.player1_steam_id === steamId;
  const opponentId = isPlayer1 ? match.player2_steam_id : match.player1_steam_id;
  const opponentName = isPlayer1
    ? (match.player2_name || match.player2_steam_id)
    : (match.player1_name || match.player1_steam_id);
  const won = match.winner_steam_id === steamId;
  const ratingBefore = isPlayer1 ? match.player1_rating_before : match.player2_rating_before;
  const ratingAfter = isPlayer1 ? match.player1_rating_after : match.player2_rating_after;
  const delta = ratingAfter - ratingBefore;

  const playerChar = isPlayer1 ? match.player1_character : match.player2_character;
  const opponentChar = isPlayer1 ? match.player2_character : match.player1_character;

  return (
    <tr className="hover:bg-neutral-800/50">
      <td className="px-4 py-3">
        <Link href={`/player/${opponentId}`} className="text-purple-400 hover:underline">
          {opponentName}
        </Link>
      </td>
      <td className="px-4 py-3">
        <span
          className={`inline-block rounded px-2 py-0.5 text-xs font-semibold ${
            won ? "bg-green-900/50 text-green-400" : "bg-red-900/50 text-red-400"
          }`}
        >
          {won ? "Win" : "Loss"}
        </span>
      </td>
      <td className="px-4 py-3 text-xs">
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-1.5">
            <img src={getCharacterIcon(playerChar)} alt={playerChar} className="h-6 w-6 object-contain" />
            <span className="text-purple-300">{getCharacterName(playerChar)}</span>
          </div>
          <span className="text-neutral-600">vs</span>
          <div className="flex items-center gap-1.5">
            <img src={getCharacterIcon(opponentChar)} alt={opponentChar} className="h-6 w-6 object-contain" />
            <span className="text-neutral-400">{getCharacterName(opponentChar)}</span>
          </div>
        </div>
      </td>
      <td className="px-4 py-3">
        <span className="text-neutral-400">{Math.round(ratingBefore)}</span>
        <span className="mx-1 text-neutral-600">→</span>
        <span className={delta >= 0 ? "text-green-400" : "text-red-400"}>
          {Math.round(ratingAfter)}
        </span>
      </td>
      <td className="px-4 py-3 text-neutral-400">{formatDate(match.created_at)}</td>
    </tr>
  );
}
