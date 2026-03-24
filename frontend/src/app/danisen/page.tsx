"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { motion } from "framer-motion";
import { DanisenBadge, ratingToRank } from "@/components/DanisenBadge";
import { rankName } from "@/lib/utils";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

const FADE_UP = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0 },
  transition: { duration: 0.3 }
};

const STAGGER_CONTAINER = {
  animate: {
    transition: {
      staggerChildren: 0.05
    }
  }
};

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

// Rank thresholds for the reference card
const RANK_THRESHOLDS = Array.from({ length: 15 }, (_, i) => ({
  rank: i + 1,
  minRating: 1000 + i * 100,
  maxRating: i === 14 ? "∞" : String(1000 + (i + 1) * 100 - 1),
}));

export default function DanisenPage() {
  const [players, setPlayers] = useState<Player[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch(`${API_URL}/api/players?limit=100&offset=0`, {
      credentials: "include",
    })
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data) => setPlayers(data.players ?? []))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  return (
    <main className="mx-auto max-w-5xl px-4 py-8">
      <h1 className="mb-6 text-3xl font-bold text-fuchsia-400">
        Danisen Leaderboard
      </h1>

      {loading && <p className="text-gray-400">Loading…</p>}
      {error && <p className="text-red-400">Error: {error}</p>}

      {!loading && !error && (
        <div className="overflow-x-auto rounded-lg border border-gray-800">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-gray-700 bg-gray-900/60 text-xs uppercase text-gray-400">
              <tr>
                <th className="w-12 px-4 py-3">#</th>
                <th className="px-4 py-3">Dan</th>
                <th className="px-4 py-3">Player</th>
                <th className="px-4 py-3 text-right">Rating</th>
                <th className="px-4 py-3 text-right">RD</th>
                <th className="px-4 py-3 text-right">Last Updated</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-800">
              {players.map((p, i) => (
                <motion.tr
                  key={p.steam_id}
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  transition={{ delay: i * 0.02 }}
                  className="transition-colors hover:bg-purple-900/10"
                >
                  <td className="px-4 py-3 font-mono text-gray-500">
                    {i + 1}
                  </td>
                  <td className="px-4 py-3">
                    <DanisenBadge rating={p.rating} />
                  </td>
                  <td className="px-4 py-3">
                    <Link
                      href={`/player/${p.steam_id}`}
                      className="font-medium text-fuchsia-300 transition-colors hover:text-fuchsia-200 hover:underline decoration-fuchsia-500/50 underline-offset-4"
                    >
                      {p.display_name}
                    </Link>
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {Math.round(p.rating)}
                  </td>
                  <td className="px-4 py-3 text-right font-mono text-gray-400">
                    ±{Math.round(p.rd)}
                  </td>
                  <td className="px-4 py-3 text-right text-gray-400">
                    {new Date(p.last_updated).toLocaleDateString()}
                  </td>
                </motion.tr>
              ))}
              {players.length === 0 && (
                <tr>
                  <td
                    colSpan={6}
                    className="px-4 py-8 text-center text-gray-500"
                  >
                    No players found.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* Rank threshold reference card */}
      <section className="mt-10 pb-12">
        <h2 className="mb-4 text-xl font-semibold text-gray-300">
          Rank Thresholds
        </h2>
        <motion.div 
          initial="initial"
          animate="animate"
          variants={STAGGER_CONTAINER}
          className="grid grid-cols-2 gap-2 sm:grid-cols-3 md:grid-cols-5"
        >
          {RANK_THRESHOLDS.map((t) => (
            <motion.div
              key={t.rank}
              variants={FADE_UP}
              whileHover={{ scale: 1.05, borderColor: "rgba(168, 85, 247, 0.4)", backgroundColor: "rgba(168, 85, 247, 0.05)" }}
              className="flex items-center gap-2 rounded border border-gray-800 bg-gray-900/40 px-3 py-2 cursor-default transition-all"
            >
              <DanisenBadge rating={t.minRating} />
              <span className="text-xs text-gray-400">
                {t.minRating}–{t.maxRating}
              </span>
            </motion.div>
          ))}
        </motion.div>
      </section>
    </main>
  );
}
