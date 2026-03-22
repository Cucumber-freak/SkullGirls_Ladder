"use client";

import Link from "next/link";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Player } from "@/lib/types";

export default function Navbar() {
  const queryClient = useQueryClient();
  const { data: user } = useQuery<Player>({
    queryKey: ["me"],
    queryFn: api.getMe,
    retry: false,
  });

  const handleLogout = async () => {
    try {
      await api.logout();
      // Immediately clear the query data to update UI
      queryClient.setQueryData(["me"], null);
      // Then invalidate to ensure it stays cleared
      await queryClient.invalidateQueries({ queryKey: ["me"] });
    } catch (error) {
      console.error("Logout failed:", error);
    }
  };

  return (
    <nav className="bg-[#16161e] border-b border-[#2a2a3a] px-6 py-3 flex items-center justify-between">
      <div className="flex items-center gap-6">
        <Link href="/" className="text-lg font-bold text-purple-400 hover:text-purple-300">
          Skullgirls Ladder
        </Link>
        <div className="flex gap-4 text-sm">
          <Link href="/" className="text-gray-300 hover:text-white">Home</Link>
          <Link href="/danisen" className="text-gray-300 hover:text-white">Danisen</Link>
          <Link href="/download" className="text-gray-300 hover:text-white">Download</Link>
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
