"use client";

import Link from "next/link";
import { useState, useEffect, useRef } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Player } from "@/lib/types";
import { useRouter } from "next/navigation";
import { motion, AnimatePresence } from "framer-motion";

const FADE_UP = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0 },
  transition: { duration: 0.2 }
};

const STAGGER_RESULTS = {
  animate: {
    transition: {
      staggerChildren: 0.05
    }
  }
};

export default function Navbar() {
  const router = useRouter();
  const [searchQuery, setSearchQuery] = useState("");
  const [showResults, setShowResults] = useState(false);
  const searchRef = useRef<HTMLDivElement>(null);
  const queryClient = useQueryClient();

  const { data: user } = useQuery<Player>({
    queryKey: ["me"],
    queryFn: api.getMe,
    retry: false,
  });

  const { data: searchResults } = useQuery({
    queryKey: ["search", searchQuery],
    queryFn: () => api.searchPlayers(searchQuery),
    enabled: searchQuery.length >= 2,
  });

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (searchRef.current && !searchRef.current.contains(event.target as Node)) {
        setShowResults(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const handleLogout = async () => {
    try {
      await api.logout();
      queryClient.setQueryData(["me"], null);
      await queryClient.invalidateQueries({ queryKey: ["me"] });
    } catch (error) {
      console.error("Logout failed:", error);
    }
  };

  return (
    <nav className="bg-[#16161e] border-b border-[#2a2a3a] px-6 py-3 flex items-center justify-between">
      <div className="flex items-center gap-8 flex-1">
        <Link href="/" className="text-lg font-bold text-purple-400 hover:text-purple-300 shrink-0">
          Skullgirls Ladder
        </Link>
        
        {/* Search Bar */}
        <div className="relative max-w-md w-full" ref={searchRef}>
          <input
            type="text"
            placeholder="Search players by name or SteamID..."
            className="w-full bg-[#1a1b26] border border-[#2a2a3a] rounded-md px-4 py-1.5 text-sm text-gray-200 focus:outline-none focus:border-purple-500 focus:ring-1 focus:ring-purple-500 transition-all"
            value={searchQuery}
            onChange={(e) => {
              setSearchQuery(e.target.value);
              setShowResults(true);
            }}
            onFocus={() => setShowResults(true)}
          />
          
          {showResults && searchQuery.length >= 2 && searchResults && (
            <motion.div 
              initial="initial"
              animate="animate"
              variants={STAGGER_RESULTS}
              className="absolute top-full left-0 right-0 mt-2 bg-[#1a1b26] border border-[#2a2a3a] rounded-md shadow-xl z-50 overflow-hidden max-h-80 overflow-y-auto"
            >
              {searchResults.length > 0 ? (
                searchResults.map((player) => (
                  <motion.button
                    variants={FADE_UP}
                    key={player.steam_id}
                    onClick={() => {
                      router.push(`/player/${player.steam_id}`);
                      setShowResults(false);
                      setSearchQuery("");
                    }}
                    className="w-full px-4 py-2 text-left hover:bg-[#2a2a3a] flex items-center gap-3 transition-colors border-b border-[#2a2a3a] last:border-0"
                  >
                    <img 
                      src={player.avatar_url || "/characters/unknown.png"} 
                      alt="" 
                      className="w-8 h-8 rounded-full bg-[#16161e]"
                    />
                    <div className="flex flex-col">
                      <span className="text-sm font-medium text-gray-200">{player.display_name}</span>
                      <span className="text-xs text-gray-500">{player.steam_id}</span>
                    </div>
                  </motion.button>
                ))
              ) : (
                <div className="px-4 py-3 text-sm text-gray-500 text-center">No players found</div>
              )}
            </motion.div>
          )}
        </div>

        <div className="flex gap-6 text-sm">
          {[
            { name: "Home", href: "/" },
            { name: "Danisen", href: "/danisen" },
            { name: "Download", href: "/download" }
          ].map((link) => (
            <motion.div
              key={link.name}
              whileHover={{ y: -2 }}
              transition={{ type: "spring", stiffness: 400, damping: 10 }}
            >
              <Link 
                href={link.href} 
                className="text-gray-300 hover:text-white whitespace-nowrap transition-colors relative group"
              >
                {link.name}
                <span className="absolute -bottom-1 left-0 w-0 h-0.5 bg-purple-500 transition-all group-hover:w-full" />
              </Link>
            </motion.div>
          ))}
        </div>
      </div>
      <div className="flex items-center gap-3">
        {user ? (
          <>
            <Link
              href={`/player/${user.steam_id}`}
              className="text-sm text-gray-300 hover:text-white"
            >
              {user.display_name}
            </Link>
            <button
              onClick={handleLogout}
              className="text-sm px-3 py-1 rounded bg-[#2a2a3a] text-gray-300 hover:bg-[#3a3a4a] hover:text-white"
            >
              Logout
            </button>
          </>
        ) : (
          <a
            href={api.getSteamLoginURL()}
            className="text-sm px-3 py-1 rounded bg-purple-700 text-white hover:bg-purple-600"
          >
            Login with Steam
          </a>
        )}
      </div>
    </nav>
  );
}
