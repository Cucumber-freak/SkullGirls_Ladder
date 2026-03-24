"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { motion } from "framer-motion";
import { api } from "@/lib/api";
import { formatTimeAgo } from "@/lib/utils";
import type { Match } from "@/lib/types";
import { getCharacterIcon } from "@/lib/characters";

// Константы для анимаций, чтобы код был чище
const FADE_UP = {
  initial: { opacity: 0, y: 20 },
  animate: { opacity: 1, y: 0 },
  transition: { duration: 0.5, ease: "easeOut" }
};

const STAGGER_CONTAINER = {
  animate: {
    transition: {
      staggerChildren: 0.1 // Каждая дочерняя карточка будет появляться с задержкой 0.1с
    }
  }
};

function RatingDelta({ before, after }: { before: number; after: number }) {
  const delta = Math.round(after - before);
  const sign = delta >= 0 ? "+" : "";
  const color = delta >= 0 ? "text-green-400" : "text-red-400";
  return <span className={`font-mono text-sm ${color}`}>{sign}{delta}</span>;
}

function MatchCard({ match }: { match: Match }) {
  const p1Won = match.winner_steam_id === match.player1_steam_id;

  return (
    <motion.div 
      variants={FADE_UP} // Наследует анимацию появления
      whileHover={{ scale: 1.02, backgroundColor: "rgba(39, 39, 42, 0.8)" }} // Эффект при наведении
      className="flex items-center justify-between rounded-lg border border-purple-900/30 bg-zinc-900/60 px-4 py-3 cursor-default transition-colors"
    >
      <div className="flex items-center gap-4">
        <div className="flex items-center gap-2">
          <img
            src={getCharacterIcon(match.player1_character)}
            alt={match.player1_character}
            className="h-8 w-8 object-contain"
          />
          <Link 
            href={`/player/${match.player1_steam_id}`}
            className={`font-semibold transition-colors hover:text-purple-400 hover:underline decoration-purple-500/50 underline-offset-4 ${
              p1Won ? "text-purple-300" : "text-zinc-400"
            }`}
          >
            {match.player1_name || match.player1_steam_id}
          </Link>
        </div>
        <span className="text-zinc-600 text-sm">vs</span>
        <div className="flex items-center gap-2">
          <Link 
            href={`/player/${match.player2_steam_id}`}
            className={`font-semibold transition-colors hover:text-purple-400 hover:underline decoration-purple-500/50 underline-offset-4 ${
              !p1Won ? "text-purple-300" : "text-zinc-400"
            }`}
          >
            {match.player2_name || match.player2_steam_id}
          </Link>
          <img
            src={getCharacterIcon(match.player2_character)}
            alt={match.player2_character}
            className="h-8 w-8 object-contain"
          />
        </div>
      </div>
      <div className="flex items-center gap-4 text-right">
        <div className="flex flex-col items-end gap-0.5">
          <RatingDelta before={match.player1_rating_before} after={match.player1_rating_after} />
          <RatingDelta before={match.player2_rating_before} after={match.player2_rating_after} />
        </div>
        <span className="text-xs text-zinc-500 w-16 text-right">
          {formatTimeAgo(match.created_at)}
        </span>
      </div>
    </motion.div>
  );
}

export default function Home() {
  const stats = useQuery({
    queryKey: ["stats"],
    queryFn: api.getStats,
  });

  const recentMatches = useQuery({
    queryKey: ["recentMatches"],
    queryFn: () => api.getRecentMatches(10),
  });

  return (
    <div className="flex flex-col items-center px-4 py-12 sm:px-8">
      {/* Hero Section */}
      <motion.section 
        initial="initial"
        animate="animate"
        variants={STAGGER_CONTAINER}
        className="mb-12 max-w-2xl text-center"
      >
        <motion.h1 
          variants={FADE_UP}
          className="mb-3 text-4xl font-extrabold tracking-tight text-purple-300 sm:text-5xl"
        >
          Skullgirls 2nd Encore Ranked Ladder
        </motion.h1>
        <motion.p 
          variants={FADE_UP}
          className="text-lg text-zinc-400"
        >
          Competitive rankings powered by the Glicko-2 rating system with
          Danisen ranks from 1st&nbsp;Dan to 15th&nbsp;Dan.
        </motion.p>
      </motion.section>

      {/* Stats bar */}
      <motion.section 
        initial="initial"
        animate="animate"
        variants={STAGGER_CONTAINER}
        className="mb-12 flex gap-6 sm:gap-10"
      >
        <StatCard
          label="Players"
          value={stats.data?.total_players}
          loading={stats.isLoading}
        />
        <StatCard
          label="Matches"
          value={stats.data?.total_matches}
          loading={stats.isLoading}
        />
      </motion.section>

      {/* Recent matches */}
      <section className="w-full max-w-2xl">
        <motion.h2 
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.3 }}
          className="mb-4 text-xl font-bold text-zinc-200"
        >
          Recent Matches
        </motion.h2>
        
        {recentMatches.isLoading && (
          <p className="text-zinc-500">Loading...</p>
        )}
        
        {recentMatches.data && (
          <motion.div 
            initial="initial"
            animate="animate"
            variants={STAGGER_CONTAINER}
            className="flex flex-col gap-3"
          >
            {(recentMatches.data.matches?.length ?? 0) === 0 ? (
              <p className="text-zinc-500">No matches played yet.</p>
            ) : (
              recentMatches.data.matches?.map((m) => (
                <MatchCard key={m.id} match={m} />
              ))
            )}
          </motion.div>
        )}
      </section>
    </div>
  );
}

function StatCard({
  label,
  value,
  loading,
}: {
  label: string;
  value?: number;
  loading: boolean;
}) {
  return (
    <motion.div 
      variants={FADE_UP} // Появится плавно в составе контейнера
      whileHover={{ y: -5, borderColor: "rgba(168, 85, 247, 0.4)" }}
      className="flex flex-col items-center rounded-lg border border-purple-900/40 bg-zinc-900/50 px-8 py-5 transition-colors"
    >
      <span className="text-3xl font-bold text-purple-400">
        {loading ? "—" : (value ?? 0).toLocaleString()}
      </span>
      <span className="mt-1 text-sm text-zinc-400">{label}</span>
    </motion.div>
  );
}
